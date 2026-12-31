// Package auth owns accounts and sessions: sign-up, sign-in, sign-out, the
// session lookup, the Team page's account endpoints, and the RequireRole
// middleware every later story puts in front of its routes.
//
// A session is a random 32-byte token in an HTTP-only cookie; only its SHA-256
// is stored. The role is read from accounts on every request, so a role change
// applies on the person's next request. There is no signing key: nothing is
// signed.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"slices"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/limits"
	"github.com/ThanhNV121097/project-19560779/backend/internal/password"
	"github.com/ThanhNV121097/project-19560779/backend/internal/ratelimit"
)

// Roles an account can hold.
const (
	RoleManager = "manager"
	RoleDriver  = "driver"
)

// CookieName is the session cookie.
const CookieName = "runsheet_session"

// SessionTTL is how long a session lasts from sign-in; use does not extend it.
const SessionTTL = 14 * 24 * time.Hour

// Mismatch is the one message a failed sign-in answers, whichever half was wrong.
const Mismatch = "That email and password do not match."

// Principal is who a request is from, read from the session and never from the
// request.
type Principal struct {
	ID    string
	Name  string
	Email string
	Role  string
}

// Session is what sign-up, sign-in and the session lookup answer. It has no
// field for a password or its hash.
type Session struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// Service is the auth package's handlers over one database pool.
type Service struct {
	pool      *pgxpool.Pool
	dummyHash string
	secure    bool

	// SignUpLimit and SignInLimit are the public writes' allowances.
	SignUpLimit, SignInLimit *ratelimit.Limiter
}

// current is the service RequireRole asks. It is set once, by New, before the
// server listens.
var current atomic.Pointer[Service]

// New makes the service and makes it the one RequireRole uses. The dummy hash
// is what sign-in checks an unknown email against, so a refusal takes as long
// whichever half was wrong.
func New(pool *pgxpool.Pool) (*Service, error) {
	dummy, err := password.Hash("a password nobody has")
	if err != nil {
		return nil, err
	}
	s := &Service{
		pool:        pool,
		dummyHash:   dummy,
		secure:      os.Getenv("APP_ENV") == "production",
		SignUpLimit: limits.SignUp,
		SignInLimit: limits.SignIn,
	}
	current.Store(s)
	return s, nil
}

type ctxKey struct{}

// From is the principal RequireRole put on the request's context.
func From(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

// RequireRole answers 401 to a request with no valid session and 403 to one
// whose role is not in roles, before the handler runs. With no roles any valid
// session passes. A database failure is 500/503, never 401: an outage does not
// sign anybody out.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s := current.Load()
			if s == nil {
				fail(w, r, errors.New("auth: RequireRole used before auth.New"))
				return
			}
			p, err := s.principal(r)
			if err != nil {
				fail(w, r, err)
				return
			}
			if len(roles) > 0 && !slices.Contains(roles, p.Role) {
				apikit.Write(w, r, apikit.E(http.StatusForbidden, apikit.CodeDenied, "You do not have access to this."))
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, p)))
		})
	}
}

// principal is ERD Q3: the account behind the request's cookie, with the role it
// has now.
func (s *Service) principal(r *http.Request) (Principal, error) {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return Principal{}, apikit.Unauthenticated()
	}
	raw, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil || len(raw) != tokenBytes {
		return Principal{}, apikit.Unauthenticated()
	}
	sum := sha256.Sum256(raw)
	var p Principal
	err = s.pool.QueryRow(r.Context(), `
		SELECT a.id::text, a.name, a.email, a.role
		FROM sessions s JOIN accounts a ON a.id = s.account_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, sum[:]).Scan(&p.ID, &p.Name, &p.Email, &p.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, apikit.Unauthenticated()
	}
	return p, err
}

const tokenBytes = 32

// newToken is a fresh cookie value and the digest that is stored for it.
func newToken() (cookie string, digest []byte, err error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	sum := sha256.Sum256(raw)
	return base64.RawURLEncoding.EncodeToString(raw), sum[:], nil
}

// startSession stores a session for the account and returns the cookie that
// names it; the caller sets it once its own work has succeeded.
func (s *Service) startSession(ctx context.Context, db execer, accountID string) (*http.Cookie, error) {
	cookie, digest, err := newToken()
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO sessions (account_id, token_hash, expires_at) VALUES ($1, $2, now() + interval '14 days')`,
		accountID, digest); err != nil {
		return nil, err
	}
	return &http.Cookie{
		Name: CookieName, Value: cookie, Path: "/", MaxAge: int(SessionTTL.Seconds()),
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode,
	}, nil
}

func (s *Service) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode,
	})
}

// Mount registers this package's routes. Paths start at /v1: the edge strips /api.
func (s *Service) Mount(mux *http.ServeMux) {
	anyone := RequireRole()
	manager := RequireRole(RoleManager)
	mux.Handle("POST /v1/auth/sign-up", s.SignUpLimit.WrapFunc(s.signUp))
	mux.Handle("POST /v1/auth/sign-in", s.SignInLimit.WrapFunc(s.signIn))
	mux.HandleFunc("POST /v1/auth/sign-out", s.signOut)
	mux.Handle("GET /v1/auth/session", anyone(http.HandlerFunc(s.session)))
	mux.Handle("GET /v1/accounts", anyone(http.HandlerFunc(s.listAccounts)))
	mux.Handle("GET /v1/accounts/{id}", anyone(http.HandlerFunc(s.getAccount)))
	mux.Handle("PUT /v1/accounts/{id}", manager(http.HandlerFunc(s.updateAccount)))
	mux.Handle("DELETE /v1/accounts/{id}", manager(http.HandlerFunc(s.deleteAccount)))
	mux.HandleFunc("POST /v1/accounts", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", http.MethodGet)
		apikit.Write(w, r, apikit.E(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Accounts are made by signing up."))
	})
}

// fail answers err through apikit and logs the ones that are the service's own.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	e := apikit.Classify(err)
	if e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path,
			"request_id", w.Header().Get(apikit.RequestIDHeader), "error", err)
	}
	apikit.Write(w, r, e)
}

// decode reads a JSON body: wrong content type is 400, as is a field v lacks.
func decode(w http.ResponseWriter, r *http.Request, v any) *apikit.Error {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request must be JSON (Content-Type: application/json).")
	}
	return apikit.Decode(w, r, v)
}

func noStore(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }
