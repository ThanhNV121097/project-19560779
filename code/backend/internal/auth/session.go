package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/password"
)

// execer is what a pool and a transaction both are.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

var emailForm = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// Limits of the account fields, counted in characters.
const (
	maxName     = 60
	maxEmail    = 100
	maxPassword = 100
)

func checkName(raw string) (string, *apikit.Detail) {
	name := strings.TrimSpace(raw)
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		return name, &apikit.Detail{Field: "name", Code: "REQUIRED", Message: "Name is required."}
	case n > maxName:
		return name, &apikit.Detail{Field: "name", Code: "TOO_LONG", Message: "Name is at most 60 characters."}
	}
	return name, nil
}

func checkEmail(raw string) (string, *apikit.Detail) {
	email := strings.ToLower(strings.TrimSpace(raw))
	switch n := utf8.RuneCountInString(email); {
	case n > maxEmail:
		return email, &apikit.Detail{Field: "email", Code: "TOO_LONG", Message: "Email is at most 100 characters."}
	case n < 3 || !emailForm.MatchString(email):
		return email, &apikit.Detail{Field: "email", Code: "INVALID_FORMAT", Message: "Email must look like name@example.com."}
	}
	return email, nil
}

func checkPassword(plain string) *apikit.Detail {
	switch n := utf8.RuneCountInString(plain); {
	case n < password.MinLength:
		return &apikit.Detail{Field: "password", Code: "TOO_SHORT", Message: "Password is at least 8 characters."}
	case n > maxPassword:
		return &apikit.Detail{Field: "password", Code: "TOO_LONG", Message: "Password is at most 100 characters."}
	}
	return nil
}

func conflict(code, message string, field string) *apikit.Error {
	return apikit.E(http.StatusConflict, apikit.CodeConflict, message, apikit.Detail{Field: field, Code: code, Message: message})
}

// isUnique reports a violation of the named unique constraint.
func isUnique(err error, constraint string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == constraint
}

type signUpBody struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// signUp is POST /v1/auth/sign-up. The role is the server's to give: the first
// account that can sign in is the manager, every later one a driver.
func (s *Service) signUp(w http.ResponseWriter, r *http.Request) {
	var body signUpBody
	if e := decode(w, r, &body); e != nil {
		apikit.Write(w, r, e)
		return
	}
	name, nameErr := checkName(body.Name)
	email, emailErr := checkEmail(body.Email)
	passErr := checkPassword(body.Password)
	var bad []apikit.Detail
	for _, d := range []*apikit.Detail{nameErr, emailErr, passErr} {
		if d != nil {
			bad = append(bad, *d)
		}
	}
	if len(bad) > 0 {
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}
	hash, err := password.Hash(body.Password) // outside the lock: bcrypt is the slow part
	if err != nil {
		fail(w, r, err)
		return
	}
	sess, cookie, err := s.createAccount(r.Context(), name, email, hash)
	if err != nil {
		fail(w, r, err)
		return
	}
	http.SetCookie(w, cookie)
	noStore(w)
	apikit.JSON(w, http.StatusCreated, sess)
}

func (s *Service) createAccount(ctx context.Context, name, email, hash string) (Session, *http.Cookie, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Session{}, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockRoles(ctx, tx); err != nil {
		return Session{}, nil, err
	}
	// ERD Q6: is there a manager who can sign in?
	var managed bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM accounts WHERE role = 'manager' AND password_hash IS NOT NULL)`).Scan(&managed); err != nil {
		return Session{}, nil, err
	}
	role := RoleDriver
	if !managed {
		role = RoleManager
	}
	sess := Session{Name: name, Email: email, Role: role}
	err = tx.QueryRow(ctx,
		`INSERT INTO accounts (name, email, role, password_hash) VALUES ($1, $2, $3, $4) RETURNING id::text`,
		name, email, role, hash).Scan(&sess.ID)
	if isUnique(err, "uq_accounts_email") {
		return Session{}, nil, conflict("EMAIL_TAKEN", "That email already has an account.", "email")
	}
	if err != nil {
		return Session{}, nil, err
	}
	cookie, err := s.startSession(ctx, tx, sess.ID)
	if err != nil {
		return Session{}, nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Session{}, nil, err
	}
	return sess, cookie, nil
}

// lockRoles serialises every flow that counts managers (merged ERD §3.1).
func lockRoles(ctx context.Context, db execer) error {
	_, err := db.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('accounts.roles'))`)
	return err
}

type signInBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// signIn is POST /v1/auth/sign-in. A wrong email, a wrong password and an
// account with no password answer the same words after the same work.
func (s *Service) signIn(w http.ResponseWriter, r *http.Request) {
	var body signInBody
	if e := decode(w, r, &body); e != nil {
		apikit.Write(w, r, e)
		return
	}
	email := strings.ToLower(strings.TrimSpace(body.Email))
	var bad []apikit.Detail
	if email == "" {
		bad = append(bad, apikit.Detail{Field: "email", Code: "REQUIRED", Message: "Email is required."})
	}
	if body.Password == "" {
		bad = append(bad, apikit.Detail{Field: "password", Code: "REQUIRED", Message: "Password is required."})
	}
	if len(bad) > 0 {
		apikit.Write(w, r, apikit.Invalid(bad...))
		return
	}
	sess, cookie, err := s.authenticate(r.Context(), email, body.Password)
	if err != nil {
		fail(w, r, err)
		return
	}
	http.SetCookie(w, cookie)
	noStore(w)
	apikit.JSON(w, http.StatusOK, sess)
}

func (s *Service) authenticate(ctx context.Context, email, plain string) (Session, *http.Cookie, error) {
	var sess Session
	var hash *string
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, name, email, role, password_hash FROM accounts WHERE email = $1`, email,
	).Scan(&sess.ID, &sess.Name, &sess.Email, &sess.Role, &hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Session{}, nil, err
	}
	check := s.dummyHash
	if hash != nil {
		check = *hash
	}
	matched := password.Check(check, plain)
	if errors.Is(err, pgx.ErrNoRows) || hash == nil || !matched {
		return Session{}, nil, apikit.E(http.StatusUnauthorized, apikit.CodeUnauth, Mismatch)
	}
	cookie, err := s.startSession(ctx, s.pool, sess.ID)
	if err != nil {
		return Session{}, nil, err
	}
	// ERD Q5: best effort, never a reason to fail a sign-in.
	if _, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at < now()`); err != nil {
		slog.Warn("purging expired sessions failed", "error", err)
	}
	return sess, cookie, nil
}

// signOut is POST /v1/auth/sign-out: it ends the session the cookie names and
// clears the cookie. With no session it still answers 204.
func (s *Service) signOut(w http.ResponseWriter, r *http.Request) {
	s.clearCookie(w)
	noStore(w)
	if c, err := r.Cookie(CookieName); err == nil {
		if raw, err := base64.RawURLEncoding.DecodeString(c.Value); err == nil && len(raw) == tokenBytes {
			sum := sha256.Sum256(raw)
			if _, err := s.pool.Exec(r.Context(), `DELETE FROM sessions WHERE token_hash = $1`, sum[:]); err != nil {
				fail(w, r, err)
				return
			}
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// session is GET /v1/auth/session: RequireRole has already read the person.
func (s *Service) session(w http.ResponseWriter, r *http.Request) {
	p, _ := From(r.Context())
	noStore(w)
	apikit.JSON(w, http.StatusOK, Session{ID: p.ID, Name: p.Name, Email: p.Email, Role: p.Role})
}
