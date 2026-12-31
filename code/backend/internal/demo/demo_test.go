package demo_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-19560779/backend/internal/dbx"
	"github.com/ThanhNV121097/project-19560779/backend/internal/demo"
	"github.com/ThanhNV121097/project-19560779/backend/migrations"
)

// testPool is a migrated database of this test's own: packages test at once,
// so each gets a schema and drops it afterwards.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("demo_test_%d", time.Now().UnixNano())
	//nolint:gosec // the schema name is made from the clock in this test, never from input
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		//nolint:gosec // same generated name as above
		_, _ = admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
	})
	if err := dbx.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	return pool
}

func start(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := testPool(t)
	ctx := context.Background()
	if err := demo.EnsureRules(ctx, pool); err != nil {
		t.Fatal(err)
	}
	loaded, err := demo.FirstStart(ctx, pool)
	if err != nil || !loaded {
		t.Fatalf("first start: loaded %v, error %v", loaded, err)
	}
	return pool
}

func scalar(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

func TestTheLateRuleExistsFromFirstStart(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if err := demo.EnsureRules(ctx, pool); err != nil {
			t.Fatal(err)
		}
	}
	var grace int
	var cutoff, intake string
	err := pool.QueryRow(ctx, "SELECT grace_minutes, to_char(day_cutoff, 'HH24:MI'), order_intake FROM settings").
		Scan(&grace, &cutoff, &intake)
	if err != nil || grace != 10 || cutoff != "18:00" || intake != "Typed in by the manager" {
		t.Fatalf("rule: %d %q %q %v", grace, cutoff, intake, err)
	}
	if n := scalar(t, pool, "SELECT count(*) FROM settings"); n != 1 {
		t.Errorf("%d settings rows", n)
	}
	if _, err := pool.Exec(ctx, "UPDATE settings SET grace_minutes = 99"); err != nil {
		t.Fatal(err)
	}
	if err := demo.EnsureRules(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if n := scalar(t, pool, "SELECT grace_minutes FROM settings"); n != 99 {
		t.Errorf("ensuring the rule overwrote a manager's change: %d", n)
	}
}

func TestTheDatabaseHoldsTheLimitsOfTheSchema(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	const insert = `INSERT INTO orders (code, customer, address, date, notes) VALUES ($1, $2, 'a', '2026-12-31', $3)`
	if _, err := pool.Exec(ctx, insert, "#1", strings.Repeat("c", 61), ""); err == nil {
		t.Error("a customer of 61 characters was accepted")
	}
	if _, err := pool.Exec(ctx, insert, "#2", "ok", strings.Repeat("n", 200)); err != nil {
		t.Errorf("notes of 200 characters refused: %v", err)
	}
	if _, err := pool.Exec(ctx, insert, "#2", "again", ""); err == nil {
		t.Error("a duplicate order code was accepted")
	}
	_, err := pool.Exec(ctx, `INSERT INTO orders (code, customer, address, date, driver_id, status)
		VALUES ('#3', 'c', 'a', '2026-12-31', gen_random_uuid(), 'assigned')`)
	if err == nil {
		t.Error("a driver that is not an account was accepted")
	}
	if _, err := pool.Exec(ctx, `INSERT INTO accounts (name, email, source, password_hash)
		VALUES ('Made Up', 'made@up.test', 'demo', 'x')`); err == nil {
		t.Error("a made-up member was given a password")
	}
	if _, err := pool.Exec(ctx, "INSERT INTO settings (id) VALUES ('other')"); err == nil {
		t.Error("a second settings row was accepted")
	}
}

func TestFirstStartLoadsTheTeamAndTheBoard(t *testing.T) {
	pool := start(t)
	ctx := context.Background()
	c, err := demo.Count(ctx, pool)
	if err != nil || c.Accounts != 8 || c.Orders < 40 {
		t.Fatalf("counts %+v, %v", c, err)
	}
	if n := scalar(t, pool, "SELECT count(*) FROM accounts WHERE source = 'demo' AND password_hash IS NULL"); n != 8 {
		t.Errorf("%d made-up members without a password", n)
	}
	if n := scalar(t, pool, "SELECT count(*) FROM accounts WHERE role = 'manager'"); n != 1 {
		t.Errorf("%d managers", n)
	}
	if n := scalar(t, pool, "SELECT count(*) FROM accounts WHERE name IN ('Mira Okafor','Sam Whitfield','Priya Nair','Jonah Reyes','Aisha Bello','Leo Marchetti','Nadia Kowalski','Ben Achterberg')"); n != 8 {
		t.Errorf("%d of the design's names", n)
	}
	today := bizclock.Today()
	for name, sql := range map[string]string{
		"delivered":              "SELECT count(*) FROM orders WHERE status = 'delivered' AND date = $1::date",
		"delivered late":         "SELECT count(*) FROM orders WHERE delivered_late",
		"assigned today":         "SELECT count(*) FROM orders WHERE status = 'assigned' AND date = $1::date",
		"assigned with no time":  "SELECT count(*) FROM orders WHERE status = 'assigned' AND date = $1::date AND due_by IS NULL",
		"waiting":                "SELECT count(*) FROM orders WHERE status = 'waiting' AND driver_id IS NULL AND date = $1::date",
		"waiting with no time":   "SELECT count(*) FROM orders WHERE status = 'waiting' AND date = $1::date AND due_by IS NULL",
		"open from an earlier day": "SELECT count(*) FROM orders WHERE status <> 'delivered' AND date < $1::date",
		"previous week":          "SELECT count(*) FROM orders WHERE date < $1::date - (extract(isodow FROM $1::date)::int - 1)",
	} {
		if scalar(t, pool, sql, today) == 0 {
			t.Errorf("no demo order: %s", name)
		}
	}
	if n := scalar(t, pool, "SELECT count(DISTINCT driver_id) FROM orders WHERE date = $1::date AND driver_id IS NOT NULL", today); n != 7 {
		t.Errorf("%d drivers have an order today, want all 7", n)
	}
	if n := scalar(t, pool, "SELECT count(*) - count(DISTINCT code) FROM orders"); n != 0 {
		t.Errorf("%d duplicate codes", n)
	}
	if n := scalar(t, pool, "SELECT count(*) FROM orders WHERE source <> 'demo'"); n != 0 {
		t.Errorf("%d orders not marked demo", n)
	}
	if n := scalar(t, pool, "SELECT count(*) FROM orders WHERE code = '#1001'"); n != 1 {
		t.Error("codes do not start at #1001")
	}
}

func TestDeliveredLateFollowsTheRuleInForce(t *testing.T) {
	pool := start(t)
	ctx := context.Background()
	if _, err := demo.Clear(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "UPDATE settings SET grace_minutes = 30"); err != nil {
		t.Fatal(err)
	}
	if _, err := demo.Load(ctx, pool); err != nil {
		t.Fatal(err)
	}
	wrong := scalar(t, pool, `SELECT count(*) FROM orders
		WHERE status = 'delivered' AND due_by IS NOT NULL
		AND date = (delivered_at AT TIME ZONE $1)::date
		AND delivered_late <> (extract(hour FROM delivered_at AT TIME ZONE $1) * 60 + extract(minute FROM delivered_at AT TIME ZONE $1)
			> extract(hour FROM due_by) * 60 + extract(minute FROM due_by) + 30)`, bizclock.Name())
	if wrong != 0 {
		t.Errorf("%d delivered orders whose late verdict ignores the grace in force", wrong)
	}
}

func TestClearKeepsTheRuleAndEveryAccountThatCanSignIn(t *testing.T) {
	pool := start(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO accounts (name, email, role, password_hash)
		VALUES ('Real Manager', 'real@example.com', 'manager', 'hash')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO orders (code, customer, address, date) VALUES ('#9000', 'Real', 'Street', '2026-12-31')`); err != nil {
		t.Fatal(err)
	}
	before, err := demo.Count(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	cleared, err := demo.Clear(ctx, pool)
	if err != nil || cleared.Accounts != before.Accounts {
		t.Fatalf("cleared %+v, %v", cleared, err)
	}
	if n := scalar(t, pool, "SELECT count(*) FROM orders"); n != 0 {
		t.Errorf("%d orders left", n)
	}
	if n := scalar(t, pool, "SELECT count(*) FROM accounts WHERE email = 'real@example.com'"); n != 1 {
		t.Error("an account that can sign in was deleted")
	}
	if n := scalar(t, pool, "SELECT count(*) FROM accounts WHERE source = 'demo'"); n != 0 {
		t.Errorf("%d made-up members left", n)
	}
	if n := scalar(t, pool, "SELECT count(*) FROM settings WHERE id = 'rules'"); n != 1 {
		t.Error("the late rule was cleared")
	}
	if again, err := demo.Clear(ctx, pool); err != nil || again != (demo.Counts{}) {
		t.Errorf("a second clear: %+v, %v", again, err)
	}
}

func TestARestartAfterAClearDoesNotLoadAgain(t *testing.T) {
	pool := start(t)
	ctx := context.Background()
	if _, err := demo.Clear(ctx, pool); err != nil {
		t.Fatal(err)
	}
	loaded, err := demo.FirstStart(ctx, pool)
	if err != nil || loaded {
		t.Fatalf("restart loaded %v, error %v", loaded, err)
	}
	if c, _ := demo.Count(ctx, pool); c != (demo.Counts{}) {
		t.Errorf("demo data came back: %+v", c)
	}
}

func TestLoadTwiceAddsNothing(t *testing.T) {
	pool := start(t)
	ctx := context.Background()
	if _, err := demo.Clear(ctx, pool); err != nil {
		t.Fatal(err)
	}
	first, err := demo.Load(ctx, pool)
	if err != nil || first.Accounts != 8 || first.Orders == 0 {
		t.Fatalf("first load %+v, %v", first, err)
	}
	second, err := demo.Load(ctx, pool)
	if err != nil || second != first {
		t.Errorf("second load %+v, want %+v (%v)", second, first, err)
	}
}

func TestTwoLoadsAtOnceLoadOnce(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	if err := demo.EnsureRules(ctx, pool); err != nil {
		t.Fatal(err)
	}
	results := make(chan demo.Counts, 2)
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			c, err := demo.Load(ctx, pool)
			results <- c
			errs <- err
		}()
	}
	a, b := <-results, <-results
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
	if a != b || a.Accounts != 8 {
		t.Errorf("concurrent loads answered %+v and %+v", a, b)
	}
	if n := scalar(t, pool, "SELECT count(*) FROM accounts"); n != 8 {
		t.Errorf("%d accounts after two simultaneous loads", n)
	}
}

func pass(next http.Handler) http.Handler { return next }

func deny(status int) func(http.Handler) http.Handler {
	return func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apikit.Write(w, r, apikit.E(status, "DENIED", "No."))
		})
	}
}

func serve(pool *pgxpool.Pool, guard func(http.Handler) http.Handler) http.Handler {
	mux := http.NewServeMux()
	demo.Mount(mux, pool, guard)
	return apikit.RequestID(mux)
}

func call(h http.Handler, method, path, contentType, body string) *httptest.ResponseRecorder {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
	}
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func counts(t *testing.T, rec *httptest.ResponseRecorder) demo.Counts {
	t.Helper()
	var c demo.Counts
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &c) != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	return c
}

func errorCode(rec *httptest.ResponseRecorder) string {
	var env struct {
		Error struct{ Code string }
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	return env.Error.Code
}

func TestTheEndpointsFollowTheContract(t *testing.T) {
	pool := start(t)
	h := serve(pool, pass)
	const js = "application/json"
	seeded := counts(t, call(h, http.MethodGet, "/v1/admin/demo", "", ""))
	if seeded.Accounts != 8 || seeded.Orders == 0 {
		t.Fatalf("counts %+v", seeded)
	}
	if rec := call(h, http.MethodGet, "/v1/admin/demo", "", ""); rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Errorf("content type %q", rec.Header().Get("Content-Type"))
	}
	if rec := call(h, http.MethodGet, "/v1/admin/demo?page=2", "", ""); rec.Code != http.StatusBadRequest || errorCode(rec) != "MALFORMED_REQUEST" {
		t.Errorf("a parameter: %d %s", rec.Code, rec.Body.String())
	}

	refused := []struct {
		name, contentType, body string
		status                  int
	}{
		{"no body", "", "", http.StatusUnprocessableEntity},
		{"empty object", js, `{}`, http.StatusUnprocessableEntity},
		{"lower case", js, `{"confirm":"clear"}`, http.StatusUnprocessableEntity},
		{"padded", js, `{"confirm":" CLEAR"}`, http.StatusUnprocessableEntity},
		{"unknown field", js, `{"confirm":"CLEAR","all":true}`, http.StatusBadRequest},
		{"not json", js, `CLEAR`, http.StatusBadRequest},
		{"wrong content type", "text/plain", `{"confirm":"CLEAR"}`, http.StatusBadRequest},
	}
	for _, c := range refused {
		rec := call(h, http.MethodPost, "/v1/admin/demo/clear", c.contentType, c.body)
		if rec.Code != c.status {
			t.Errorf("%s: %d %s, want %d", c.name, rec.Code, rec.Body.String(), c.status)
		}
		if after := counts(t, call(h, http.MethodGet, "/v1/admin/demo", "", "")); after != seeded {
			t.Errorf("%s: counts moved to %+v", c.name, after)
		}
	}
	if rec := call(h, http.MethodPost, "/v1/admin/demo/clear", js, `{"confirm":"clear"}`); !strings.Contains(rec.Body.String(), `"field":"confirm"`) {
		t.Errorf("the 422 does not name the field: %s", rec.Body.String())
	}

	rec := call(h, http.MethodPost, "/v1/admin/demo/load", js, `{"force": true}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "UNKNOWN_FIELD") {
		t.Errorf("a body on load: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(h, http.MethodPost, "/v1/admin/demo/load?force=1", "", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("a parameter on load: %d", rec.Code)
	}

	cleared := counts(t, call(h, http.MethodPost, "/v1/admin/demo/clear", js, `{"confirm":"CLEAR"}`))
	if cleared.Accounts != seeded.Accounts || cleared.Orders != seeded.Orders {
		t.Errorf("cleared %+v of %+v", cleared, seeded)
	}
	if c := counts(t, call(h, http.MethodGet, "/v1/admin/demo", "", "")); c != (demo.Counts{}) {
		t.Errorf("counts after clear: %+v", c)
	}
	first := counts(t, call(h, http.MethodPost, "/v1/admin/demo/load", "", ""))
	second := counts(t, call(h, http.MethodPost, "/v1/admin/demo/load", "", ""))
	if first.Accounts != 8 || first != second {
		t.Errorf("loads: %+v then %+v", first, second)
	}
}

func TestTheGuardDecidesBeforeAnythingIsDone(t *testing.T) {
	pool := start(t)
	before, _ := demo.Count(context.Background(), pool)
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		h := serve(pool, deny(status))
		for _, c := range []struct{ method, path, body string }{
			{http.MethodGet, "/v1/admin/demo", ""},
			{http.MethodPost, "/v1/admin/demo/load", ""},
			{http.MethodPost, "/v1/admin/demo/clear", `{"confirm":"CLEAR"}`},
		} {
			if rec := call(h, c.method, c.path, "application/json", c.body); rec.Code != status {
				t.Errorf("%s %s: %d, want %d", c.method, c.path, rec.Code, status)
			}
		}
	}
	if after, _ := demo.Count(context.Background(), pool); after != before {
		t.Errorf("a refused caller changed the data: %+v", after)
	}
}

func TestADatabaseThatRefusesAnswers503AndABrokenQueryAnswers500(t *testing.T) {
	pool := start(t)
	h := serve(pool, pass)
	if _, err := pool.Exec(context.Background(), "ALTER TABLE orders RENAME TO orders_gone"); err != nil {
		t.Fatal(err)
	}
	if rec := call(h, http.MethodGet, "/v1/admin/demo", "", ""); rec.Code != http.StatusInternalServerError || errorCode(rec) != "INTERNAL" {
		t.Errorf("a failed query: %d %s", rec.Code, rec.Body.String())
	}
	pool.Close()
	for _, c := range []struct{ method, path, body string }{
		{http.MethodGet, "/v1/admin/demo", ""},
		{http.MethodPost, "/v1/admin/demo/clear", `{"confirm":"CLEAR"}`},
		{http.MethodPost, "/v1/admin/demo/load", ""},
	} {
		rec := call(h, c.method, c.path, "application/json", c.body)
		if rec.Code != http.StatusServiceUnavailable || errorCode(rec) != "UNAVAILABLE" {
			t.Errorf("%s %s: %d %s", c.method, c.path, rec.Code, rec.Body.String())
		}
	}
}
