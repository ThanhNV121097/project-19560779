package auth_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/auth"
	"github.com/ThanhNV121097/project-19560779/backend/internal/dbx"
	"github.com/ThanhNV121097/project-19560779/backend/internal/password"
	"github.com/ThanhNV121097/project-19560779/backend/internal/ratelimit"
	"github.com/ThanhNV121097/project-19560779/backend/migrations"
)

const pass = "correct horse"

var (
	hashOnce sync.Once
	hashed   string
)

// passHash is the hash of pass, made once: bcrypt at cost 12 is slow on purpose.
func passHash(t *testing.T) string {
	t.Helper()
	hashOnce.Do(func() {
		h, err := password.Hash(pass)
		if err != nil {
			t.Fatal(err)
		}
		hashed = h
	})
	return hashed
}

type env struct {
	pool *pgxpool.Pool
	h    http.Handler
	svc  *auth.Service
}

// setup migrates a schema of its own in the test database (packages test at
// once) and mounts the auth routes on it. It skips without TEST_DATABASE_URL.
func setup(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	// unaccent lives in public, so dropping this test's schema cannot take it along.
	if _, err := admin.Exec(ctx, `CREATE EXTENSION IF NOT EXISTS unaccent WITH SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	var b [6]byte
	_, _ = rand.Read(b[:])
	schema := "auth_test_" + hex.EncodeToString(b[:])
	if _, err := admin.Exec(ctx, `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(context.Background(), `DROP SCHEMA `+schema+` CASCADE`)
		admin.Close()
	})
	if err := dbx.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	svc, err := auth.New(pool)
	if err != nil {
		t.Fatal(err)
	}
	svc.SignUpLimit = ratelimit.New(1000, time.Hour)
	svc.SignInLimit = ratelimit.New(1000, time.Hour)
	mux := http.NewServeMux()
	svc.Mount(mux)
	return &env{pool: pool, svc: svc, h: apikit.RequestID(apikit.PathGuard(mux))}
}

func (e *env) do(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func cookieOf(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.CookieName {
			return c
		}
	}
	return nil
}

func object(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("not JSON: %q", rec.Body.String())
	}
	return m
}

// errorOf is the envelope's error, with the first detail's field and code.
func errorOf(t *testing.T, rec *httptest.ResponseRecorder) (code, message, field, detail string) {
	t.Helper()
	e, _ := object(t, rec)["error"].(map[string]any)
	if e == nil {
		t.Fatalf("no error envelope: %s", rec.Body.String())
	}
	code, _ = e["code"].(string)
	message, _ = e["message"].(string)
	if ds, _ := e["details"].([]any); len(ds) > 0 {
		d, _ := ds[0].(map[string]any)
		field, _ = d["field"].(string)
		detail, _ = d["code"].(string)
	}
	return code, message, field, detail
}

func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status %d, want %d: %s", rec.Code, want, rec.Body.String())
	}
}

// seed inserts an account straight into the table and returns its id. A demo
// member has no password.
func (e *env) seed(t *testing.T, name, email, role string, signable bool) string {
	t.Helper()
	var hash *string
	source := "demo"
	if signable {
		h := passHash(t)
		hash, source = &h, "owner"
	}
	var id string
	err := e.pool.QueryRow(context.Background(),
		`INSERT INTO accounts (name, email, role, password_hash, source) VALUES ($1, $2, $3, $4, $5) RETURNING id::text`,
		name, email, role, hash, source).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// login stores a session for the account and returns its cookie.
func (e *env) login(t *testing.T, id string) *http.Cookie {
	t.Helper()
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	sum := sha256.Sum256(raw)
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO sessions (account_id, token_hash, expires_at) VALUES ($1, $2, now() + interval '14 days')`, id, sum[:]); err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: auth.CookieName, Value: base64.RawURLEncoding.EncodeToString(raw)}
}

func (e *env) count(t *testing.T, where string) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM accounts WHERE `+where).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (e *env) roleOf(t *testing.T, id string) string {
	t.Helper()
	var r string
	if err := e.pool.QueryRow(context.Background(), `SELECT role FROM accounts WHERE id = $1`, id).Scan(&r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSignUpFirstAccountIsManagerThenDriversAndNothingSecretComesBack(t *testing.T) {
	e := setup(t)
	rec := e.do("POST", "/v1/auth/sign-up", `{"name":"  Kit Ames ","email":" KIT@Example.com ","password":"correct horse"}`, nil)
	wantStatus(t, rec, 201)
	body := object(t, rec)
	if body["role"] != "manager" || body["name"] != "Kit Ames" || body["email"] != "kit@example.com" {
		t.Errorf("first sign-up: %v", body)
	}
	if len(body) != 4 || strings.Contains(rec.Body.String(), "assword") || strings.Contains(rec.Body.String(), "$2") {
		t.Errorf("the answer must hold id, name, email, role only: %s", rec.Body.String())
	}
	c := cookieOf(rec)
	if c == nil || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 14*24*3600 || c.Path != "/" {
		t.Fatalf("session cookie: %+v", c)
	}
	if rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Errorf("content type %q", rec.Header().Get("Content-Type"))
	}
	var stored string
	if err := e.pool.QueryRow(context.Background(), `SELECT password_hash FROM accounts WHERE email = 'kit@example.com'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stored, "$2") || stored == pass {
		t.Errorf("password not stored as a bcrypt hash: %q", stored)
	}

	second := e.do("POST", "/v1/auth/sign-up", `{"name":"Sam","email":"sam@example.com","password":"12345678"}`, nil)
	wantStatus(t, second, 201)
	if object(t, second)["role"] != "driver" {
		t.Errorf("second sign-up must be a driver: %s", second.Body.String())
	}

	dup := e.do("POST", "/v1/auth/sign-up", `{"name":"Kit Two","email":"kit@EXAMPLE.com","password":"12345678"}`, nil)
	wantStatus(t, dup, 409)
	if code, _, field, detail := errorOf(t, dup); code != "CONFLICT" || field != "email" || detail != "EMAIL_TAKEN" {
		t.Errorf("duplicate: %s", dup.Body.String())
	}
	if n := e.count(t, "true"); n != 2 {
		t.Errorf("%d accounts after a refused duplicate, want 2", n)
	}
}

func TestSignUpOnlyHoldsWhenNoManagerCanSignIn(t *testing.T) {
	e := setup(t)
	e.seed(t, "Mira Okafor", "mira@demo.example.com", "manager", false) // a demo manager cannot sign in
	rec := e.do("POST", "/v1/auth/sign-up", `{"name":"Kit","email":"kit@example.com","password":"12345678"}`, nil)
	wantStatus(t, rec, 201)
	if object(t, rec)["role"] != "manager" {
		t.Errorf("no manager can sign in, so the sign-up is the manager: %s", rec.Body.String())
	}
}

func TestSignUpValidationNamesEveryWrongFieldAndRefusesWhatIsNotDefined(t *testing.T) {
	e := setup(t)
	long := func(n int) string { return strings.Repeat("a", n) }
	cases := []struct {
		name, body string
		status     int
		field      string
	}{
		{"all empty", `{"name":"","email":"","password":""}`, 422, "name"},
		{"seven characters", `{"name":"Kit","email":"kit@example.com","password":"1234567"}`, 422, "password"},
		{"name of 61", `{"name":"` + long(61) + `","email":"kit@example.com","password":"12345678"}`, 422, "name"},
		{"email of 101", `{"name":"Kit","email":"` + long(89) + `@example.com","password":"12345678"}`, 422, "email"},
		{"password of 101", `{"name":"Kit","email":"kit@example.com","password":"` + long(101) + `"}`, 422, "password"},
		{"not an email", `{"name":"Kit","email":"kit.example.com","password":"12345678"}`, 422, "email"},
		{"a role of its own", `{"name":"Kit","email":"kit@example.com","password":"12345678","role":"manager"}`, 400, "role"},
		{"wrong type", `{"name":5,"email":"kit@example.com","password":"12345678"}`, 400, "name"},
	}
	for _, c := range cases {
		rec := e.do("POST", "/v1/auth/sign-up", c.body, nil)
		if rec.Code != c.status {
			t.Errorf("%s: status %d, want %d: %s", c.name, rec.Code, c.status, rec.Body.String())
			continue
		}
		if _, _, field, _ := errorOf(t, rec); field != c.field {
			t.Errorf("%s: names %q, want %q", c.name, field, c.field)
		}
	}
	empty := e.do("POST", "/v1/auth/sign-up", `{"name":"","email":"","password":""}`, nil)
	ds := object(t, empty)["error"].(map[string]any)["details"].([]any)
	if len(ds) != 3 || ds[0].(map[string]any)["field"] != "name" || ds[2].(map[string]any)["field"] != "password" {
		t.Errorf("every wrong field, in field order: %v", ds)
	}
	req := httptest.NewRequest("POST", "/v1/auth/sign-up", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	wantStatus(t, rec, 400)
	if n := e.count(t, "true"); n != 0 {
		t.Errorf("%d accounts were made by refused sign-ups", n)
	}

	// The boundary itself is accepted: 60, 100 and 100 characters.
	ok := `{"name":"` + long(60) + `","email":"` + long(88) + `@example.com","password":"` + strings.Repeat("é", 100) + `"}`
	wantStatus(t, e.do("POST", "/v1/auth/sign-up", ok, nil), 201)
}

func TestSimultaneousSignUpsWithOneEmailMakeOneAccount(t *testing.T) {
	e := setup(t)
	var wg sync.WaitGroup
	codes := make(chan int, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- e.do("POST", "/v1/auth/sign-up", `{"name":"Kit","email":"kit@example.com","password":"12345678"}`, nil).Code
		}()
	}
	wg.Wait()
	close(codes)
	created, taken := 0, 0
	for c := range codes {
		switch c {
		case 201:
			created++
		case 409:
			taken++
		}
	}
	if created != 1 || taken != 3 || e.count(t, "true") != 1 {
		t.Errorf("created %d, refused %d, accounts %d", created, taken, e.count(t, "true"))
	}
}

func TestSignInGivesOneMessageForEveryWayToBeWrong(t *testing.T) {
	e := setup(t)
	e.seed(t, "Priya Nair", "priya@example.com", "driver", true)
	e.seed(t, "Sam Whitfield", "sam@demo.example.com", "driver", false)
	var messages []string
	for _, body := range []string{
		`{"email":"priya@example.com","password":"wrong password"}`,
		`{"email":"nobody@example.com","password":"correct horse"}`,
		`{"email":"sam@demo.example.com","password":"correct horse"}`,
	} {
		rec := e.do("POST", "/v1/auth/sign-in", body, nil)
		wantStatus(t, rec, 401)
		code, msg, _, _ := errorOf(t, rec)
		if code != "UNAUTHENTICATED" || msg != "That email and password do not match." || cookieOf(rec) != nil {
			t.Errorf("%s: %s", body, rec.Body.String())
		}
		messages = append(messages, rec.Body.String())
	}
	_ = messages

	rec := e.do("POST", "/v1/auth/sign-in", `{"email":" PRIYA@Example.com","password":"correct horse"}`, nil)
	wantStatus(t, rec, 200)
	body := object(t, rec)
	if len(body) != 4 || body["role"] != "driver" || body["name"] != "Priya Nair" || strings.Contains(rec.Body.String(), "$2") {
		t.Errorf("sign-in answer: %s", rec.Body.String())
	}
	if c := cookieOf(rec); c == nil || !c.HttpOnly {
		t.Errorf("cookie: %+v", c)
	}

	empty := e.do("POST", "/v1/auth/sign-in", `{"email":"","password":""}`, nil)
	wantStatus(t, empty, 422)
	if got := object(t, empty)["error"].(map[string]any)["details"].([]any); len(got) != 2 {
		t.Errorf("both fields named: %v", got)
	}
	wantStatus(t, e.do("POST", "/v1/auth/sign-in", `{"email":"a@b.co","password":"x","extra":1}`, nil), 400)
}

func TestTheSessionLastsUntilSignOutAndFollowsTheRole(t *testing.T) {
	e := setup(t)
	wantStatus(t, e.do("GET", "/v1/auth/session", "", nil), 401)

	manager := e.seed(t, "Mira", "mira@example.com", "manager", true)
	driver := e.seed(t, "Priya", "priya@example.com", "driver", true)
	mc, dc := e.login(t, manager), e.login(t, driver)

	rec := e.do("GET", "/v1/auth/session", "", dc)
	wantStatus(t, rec, 200)
	if object(t, rec)["role"] != "driver" || object(t, rec)["name"] != "Priya" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("session: %s", rec.Body.String())
	}

	// A manager promotes the driver: the next lookup says so, no new sign-in.
	wantStatus(t, e.do("PUT", "/v1/accounts/"+driver, `{"role":"manager"}`, mc), 200)
	if got := object(t, e.do("GET", "/v1/auth/session", "", dc))["role"]; got != "manager" {
		t.Errorf("role after promotion: %v", got)
	}

	out := e.do("POST", "/v1/auth/sign-out", "", dc)
	wantStatus(t, out, 204)
	if c := cookieOf(out); c == nil || c.MaxAge >= 0 {
		t.Errorf("the cookie must be cleared: %+v", c)
	}
	wantStatus(t, e.do("GET", "/v1/auth/session", "", dc), 401)
	wantStatus(t, e.do("POST", "/v1/auth/sign-out", "", nil), 204)

	old := e.login(t, manager)
	if _, err := e.pool.Exec(context.Background(),
		`UPDATE sessions SET created_at = now() - interval '15 days', expires_at = now() - interval '1 day'`); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, e.do("GET", "/v1/auth/session", "", old), 401)
	wantStatus(t, e.do("GET", "/v1/auth/session", "", &http.Cookie{Name: auth.CookieName, Value: "not-a-token"}), 401)
}

func TestARefusedDatabaseIs503NotASignOut(t *testing.T) {
	e := setup(t)
	id := e.seed(t, "Mira", "mira@example.com", "manager", true)
	c := e.login(t, id)
	e.pool.Close()
	if rec := e.do("GET", "/v1/auth/session", "", c); rec.Code != 503 {
		t.Errorf("status %d: %s", rec.Code, rec.Body.String())
	}
}

func TestSignInIsRateLimited(t *testing.T) {
	e := setup(t)
	e.svc.SignInLimit = ratelimit.New(2, time.Hour)
	mux := http.NewServeMux()
	e.svc.Mount(mux)
	e.h = apikit.RequestID(mux)
	for i := 0; i < 2; i++ {
		wantStatus(t, e.do("POST", "/v1/auth/sign-in", `{"email":"a@b.co","password":"x"}`, nil), 401)
	}
	rec := e.do("POST", "/v1/auth/sign-in", `{"email":"a@b.co","password":"x"}`, nil)
	wantStatus(t, rec, 429)
	if rec.Header().Get("Retry-After") == "" {
		t.Error("429 without Retry-After")
	}
}

func TestAccountsListAndRecordAreScopedByRole(t *testing.T) {
	e := setup(t)
	manager := e.seed(t, "Mira Okafor", "mira@example.com", "manager", true)
	priya := e.seed(t, "Priya Nair", "priya@example.com", "driver", true)
	benedicte := e.seed(t, "Bénédicte Laurent", "bl@demo.example.com", "driver", false)
	e.seed(t, "Ben Achterberg", "ben@demo.example.com", "driver", false)
	mc, dc := e.login(t, manager), e.login(t, priya)

	wantStatus(t, e.do("GET", "/v1/accounts", "", nil), 401)
	wantStatus(t, e.do("GET", "/v1/accounts/"+priya, "", nil), 401)

	all := e.do("GET", "/v1/accounts", "", mc)
	wantStatus(t, all, 200)
	if got := object(t, all); got["total"] != float64(4) || got["page"] != float64(1) || got["limit"] != float64(20) || len(got["items"].([]any)) != 4 {
		t.Errorf("manager list: %s", all.Body.String())
	}
	if strings.Contains(all.Body.String(), "assword") || strings.Contains(all.Body.String(), "$2") {
		t.Errorf("a list must carry no password or hash: %s", all.Body.String())
	}

	own := e.do("GET", "/v1/accounts?q=ben&role=manager&limit=5", "", dc)
	wantStatus(t, own, 200)
	if object(t, own)["total"] != float64(0) {
		t.Errorf("a filter that excludes the driver answers nothing: %s", own.Body.String())
	}
	own = e.do("GET", "/v1/accounts", "", dc)
	items := object(t, own)["items"].([]any)
	if object(t, own)["total"] != float64(1) || len(items) != 1 || items[0].(map[string]any)["id"] != priya {
		t.Errorf("a driver sees only themself: %s", own.Body.String())
	}

	wantStatus(t, e.do("GET", "/v1/accounts/"+priya, "", dc), 200)
	for _, id := range []string{manager, benedicte, "not-a-uuid"} {
		if rec := e.do("GET", "/v1/accounts/"+id, "", dc); rec.Code != 404 {
			t.Errorf("a driver reading %s: %d", id, rec.Code)
		}
	}
	wantStatus(t, e.do("GET", "/v1/accounts/"+benedicte, "", mc), 200)
	wantStatus(t, e.do("GET", "/v1/accounts/00000000-0000-0000-0000-000000000000", "", mc), 404)
}

func TestTeamSearchFilterSortAndPaging(t *testing.T) {
	e := setup(t)
	manager := e.seed(t, "Mira Okafor", "mira@example.com", "manager", true)
	e.seed(t, "Bénédicte Laurent", "bl@demo.example.com", "driver", false)
	e.seed(t, "Ben Achterberg", "ben@demo.example.com", "driver", false)
	e.seed(t, "Priya Nair", "priya@example.com", "driver", true)
	mc := e.login(t, manager)

	names := func(path string) []string {
		rec := e.do("GET", path, "", mc)
		wantStatus(t, rec, 200)
		var out []string
		for _, it := range object(t, rec)["items"].([]any) {
			out = append(out, it.(map[string]any)["name"].(string))
		}
		return out
	}
	if got := names("/v1/accounts?q=BEN"); len(got) != 2 || got[0] != "Bénédicte Laurent" || got[1] != "Ben Achterberg" {
		t.Errorf("accents and case ignored, in the default order: %v", got)
	}
	if got := names("/v1/accounts?q=priya&search=name"); len(got) != 1 {
		t.Errorf("search=name: %v", got)
	}
	if got := names("/v1/accounts?q=priya&search=email"); len(got) != 1 {
		t.Errorf("search=email: %v", got)
	}
	if got := names("/v1/accounts?q=demo&search=name"); len(got) != 0 {
		t.Errorf("an email word is not found by a name search: %v", got)
	}
	if got := names("/v1/accounts?q=%25"); len(got) != 0 {
		t.Errorf("a percent sign is a character, not a wildcard: %v", got)
	}
	if got := names("/v1/accounts?role=driver"); len(got) != 3 {
		t.Errorf("drivers: %v", got)
	}
	if got := names("/v1/accounts?role=manager&role=driver&role="); len(got) != 4 {
		t.Errorf("both roles: %v", got)
	}
	if got := names("/v1/accounts?sort=-name&limit=2&page=1"); len(got) != 2 || got[0] != "Priya Nair" {
		t.Errorf("sort -name: %v", got)
	}
	big := e.do("GET", "/v1/accounts?limit=1000", "", mc)
	if object(t, big)["limit"] != float64(100) {
		t.Errorf("limit is held at 100: %s", big.Body.String())
	}
	for path, want := range map[string]int{
		"/v1/accounts?colour=red": 400, "/v1/accounts?page=0": 422, "/v1/accounts?limit=x": 422,
		"/v1/accounts?role=boss": 422, "/v1/accounts?sort=password_hash": 422, "/v1/accounts?search=password_hash": 422,
	} {
		if rec := e.do("GET", path, "", mc); rec.Code != want {
			t.Errorf("%s: %d, want %d", path, rec.Code, want)
		}
	}
}

func TestOnlyAManagerChangesAnAccountAndTheLastManagerStays(t *testing.T) {
	e := setup(t)
	manager := e.seed(t, "Mira Okafor", "mira@example.com", "manager", true)
	priya := e.seed(t, "Priya Nair", "priya@example.com", "driver", true)
	sam := e.seed(t, "Sam", "sam@demo.example.com", "driver", false)
	demoManager := e.seed(t, "Demo Boss", "boss@demo.example.com", "manager", false)
	mc, dc := e.login(t, manager), e.login(t, priya)

	wantStatus(t, e.do("PUT", "/v1/accounts/"+priya, `{"role":"manager"}`, nil), 401)
	wantStatus(t, e.do("PUT", "/v1/accounts/"+priya, `{"role":"manager"}`, dc), 403)
	if e.roleOf(t, priya) != "driver" {
		t.Error("a driver's refused request changed the role")
	}

	rec := e.do("PUT", "/v1/accounts/"+sam, `{"name":" Sam W ","email":"SAM.W@example.com","role":"manager","id":"x","updated_at":"y"}`, mc)
	wantStatus(t, rec, 200)
	if got := object(t, rec); got["name"] != "Sam W" || got["email"] != "sam.w@example.com" || got["role"] != "manager" || got["updated_at"] == nil {
		t.Errorf("edit: %s", rec.Body.String())
	}
	same := e.do("PUT", "/v1/accounts/"+manager, `{"email":"MIRA@example.com"}`, mc)
	wantStatus(t, same, 200)

	for _, c := range []struct{ name, id, body, field, detail string }{
		{"email held by another", priya, `{"email":"Mira@example.com"}`, "email", "ALREADY_USED"},
		{"unknown field", priya, `{"password":"12345678"}`, "password", "UNKNOWN_FIELD"},
		{"role outside the set", priya, `{"role":"boss"}`, "role", "INVALID_VALUE"},
		{"name of 61", priya, `{"name":"` + strings.Repeat("n", 61) + `"}`, "name", "TOO_LONG"},
		{"name of the wrong type", priya, `{"name":null}`, "name", "INVALID_TYPE"},
	} {
		rec := e.do("PUT", "/v1/accounts/"+c.id, c.body, mc)
		if _, _, field, detail := errorOf(t, rec); rec.Code != 422 || field != c.field || detail != c.detail {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body.String())
		}
	}
	wantStatus(t, e.do("PUT", "/v1/accounts/00000000-0000-0000-0000-000000000000", `{"name":"x"}`, mc), 404)
	wantStatus(t, e.do("PUT", "/v1/accounts/"+priya, `[1]`, mc), 400)
	wantStatus(t, e.do("PUT", "/v1/accounts/"+priya, `{"name":"a"} {"name":"b"}`, mc), 400)

	// Sam is a signable-less manager, Mira the only one who can sign in.
	last := e.do("PUT", "/v1/accounts/"+manager, `{"role":"driver"}`, mc)
	wantStatus(t, last, 409)
	if code, _, _, detail := errorOf(t, last); code != "CONFLICT" || detail != "LAST_MANAGER" || e.roleOf(t, manager) != "manager" {
		t.Errorf("last manager: %s", last.Body.String())
	}
	wantStatus(t, e.do("PUT", "/v1/accounts/"+demoManager, `{"role":"driver"}`, mc), 200) // cannot sign in: not the last
	wantStatus(t, e.do("PUT", "/v1/accounts/"+priya, `{"role":"manager"}`, mc), 200)
	wantStatus(t, e.do("PUT", "/v1/accounts/"+manager, `{"role":"driver"}`, mc), 200) // Priya can now sign in as manager
}

func TestDeleteRefusesYourselfTheLastManagerAndAnAccountWithOrders(t *testing.T) {
	e := setup(t)
	manager := e.seed(t, "Mira", "mira@example.com", "manager", true)
	other := e.seed(t, "Kit", "kit@example.com", "manager", true)
	priya := e.seed(t, "Priya", "priya@example.com", "driver", true)
	sam := e.seed(t, "Sam", "sam@example.com", "driver", true)
	mc, dc := e.login(t, manager), e.login(t, priya)

	wantStatus(t, e.do("DELETE", "/v1/accounts/"+sam, "", nil), 401)
	wantStatus(t, e.do("DELETE", "/v1/accounts/"+sam, "", dc), 403)

	self := e.do("DELETE", "/v1/accounts/"+manager, "", mc)
	wantStatus(t, self, 409)
	if code, msg, _, detail := errorOf(t, self); code != "CONFLICT" || detail != "SELF_DELETE" || msg != "You cannot delete your own account." {
		t.Errorf("self delete: %s", self.Body.String())
	}
	wantStatus(t, e.do("GET", "/v1/auth/session", "", mc), 200)

	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO orders (code, customer, address, driver_id, date, status) VALUES ('#1001', 'Cafe', '1 Quay St', $1, current_date, 'assigned')`, priya); err != nil {
		t.Fatal(err)
	}
	owns := e.do("DELETE", "/v1/accounts/"+priya, "", mc)
	wantStatus(t, owns, 409)
	if _, _, _, detail := errorOf(t, owns); detail != "HAS_ORDERS" || e.count(t, "id = '"+priya+"'") != 1 {
		t.Errorf("has orders: %s", owns.Body.String())
	}

	wantStatus(t, e.do("DELETE", "/v1/accounts/00000000-0000-0000-0000-000000000000", "", mc), 404)
	ok := e.do("DELETE", "/v1/accounts/"+sam, "", mc)
	wantStatus(t, ok, 204)
	wantStatus(t, e.do("GET", "/v1/accounts/"+sam, "", mc), 404)

	// A manager that cannot sign in is the caller here: Kit is then the last who can.
	boss := e.seed(t, "Demo Boss", "boss@demo.example.com", "manager", false)
	bc := e.login(t, boss)
	if _, err := e.pool.Exec(context.Background(), `DELETE FROM accounts WHERE id = $1`, manager); err != nil {
		t.Fatal(err)
	}
	last := e.do("DELETE", "/v1/accounts/"+other, "", bc)
	wantStatus(t, last, 409)
	if _, _, _, detail := errorOf(t, last); detail != "LAST_MANAGER" {
		t.Errorf("last manager: %s", last.Body.String())
	}
}

func TestNoAccountIsMadeThroughTheCollectionAndEveryRouteIsUnderV1(t *testing.T) {
	e := setup(t)
	rec := e.do("POST", "/v1/accounts", `{"name":"Kit"}`, nil)
	wantStatus(t, rec, 405)
	if rec.Header().Get("Allow") != "GET" {
		t.Errorf("Allow %q", rec.Header().Get("Allow"))
	}
	if code, _, _, _ := errorOf(t, rec); code != "METHOD_NOT_ALLOWED" {
		t.Errorf("code %s", code)
	}
	if rec := e.do("GET", "/api/v1/auth/session", "", nil); rec.Code == 200 || rec.Code == 401 {
		t.Errorf("the /api prefix is the edge's: %d", rec.Code)
	}
}

func TestStartingAccountsAreMadeOnceAndFollowTheirPair(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	getenv := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

	if err := auth.EnsureStartingAccounts(ctx, e.pool, getenv(map[string]string{"MANAGER_EMAIL": "boss@example.com"})); err != nil {
		t.Fatal(err)
	}
	if e.count(t, "true") != 0 {
		t.Fatal("a pair with an empty value must be skipped")
	}

	pair := map[string]string{"MANAGER_EMAIL": " Boss@Example.com ", "MANAGER_PASSWORD": "first password", "DRIVER_EMAIL": "van@example.com", "DRIVER_PASSWORD": "van password"}
	if err := auth.EnsureStartingAccounts(ctx, e.pool, getenv(pair)); err != nil {
		t.Fatal(err)
	}
	var before, after string
	read := func(into *string) {
		if err := e.pool.QueryRow(ctx, `SELECT password_hash FROM accounts WHERE email = 'boss@example.com' AND role = 'manager' AND source = 'owner'`).Scan(into); err != nil {
			t.Fatal(err)
		}
	}
	read(&before)
	if err := auth.EnsureStartingAccounts(ctx, e.pool, getenv(pair)); err != nil {
		t.Fatal(err)
	}
	read(&after)
	if before != after || e.count(t, "true") != 2 {
		t.Error("a second start with the same pair must change nothing")
	}
	if !password.Check(after, "first password") {
		t.Error("the starting password must check")
	}

	pair["MANAGER_PASSWORD"] = "second password"
	if err := auth.EnsureStartingAccounts(ctx, e.pool, getenv(pair)); err != nil {
		t.Fatal(err)
	}
	read(&after)
	if !password.Check(after, "second password") || password.Check(after, "first password") {
		t.Error("a changed password must be set")
	}

	// With a starting manager, a sign-up is a driver.
	rec := e.do("POST", "/v1/auth/sign-up", `{"name":"Kit","email":"kit@example.com","password":"12345678"}`, nil)
	wantStatus(t, rec, 201)
	if object(t, rec)["role"] != "driver" {
		t.Errorf("sign-up beside a starting manager: %s", rec.Body.String())
	}
}
