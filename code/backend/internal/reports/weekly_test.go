package reports_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-19560779/backend/internal/auth"
	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-19560779/backend/internal/board"
	"github.com/ThanhNV121097/project-19560779/backend/internal/dbx"
	"github.com/ThanhNV121097/project-19560779/backend/internal/demo"
	"github.com/ThanhNV121097/project-19560779/backend/internal/reports"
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
	schema := fmt.Sprintf("reports_test_%d", time.Now().UnixNano())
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
		_, _ = admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
	})
	if err := dbx.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	if err := demo.EnsureRules(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func at(day string, h, m int) time.Time {
	t, err := bizclock.At(day, fmt.Sprintf("%02d:%02d", h, m))
	if err != nil {
		panic(err)
	}
	return t
}

type env struct {
	t       *testing.T
	pool    *pgxpool.Pool
	h       http.Handler
	manager string
	driver  string
	priya   string
	n       int
}

// newEnv is a server whose business clock reads now, with a manager and one
// driver (Priya Nair) signed in.
func newEnv(t *testing.T, now time.Time) *env {
	t.Helper()
	pool := testPool(t)
	if _, err := auth.New(pool); err != nil {
		t.Fatal(err)
	}
	clock := func() time.Time { return now }
	mux := http.NewServeMux()
	reports.Mount(mux, pool, auth.RequireRole("manager"), clock)
	board.Mount(mux, pool, auth.RequireRole("manager"), clock)
	e := &env{t: t, pool: pool, h: mux}
	_, e.manager = e.account("Maya Manager", "maya@example.com", "manager", true)
	e.priya, e.driver = e.account("Priya Nair", "priya@example.com", "driver", true)
	return e
}

func (e *env) account(name, email, role string, signIn bool) (id, cookie string) {
	e.t.Helper()
	ctx := context.Background()
	if err := e.pool.QueryRow(ctx,
		`INSERT INTO accounts (name, email, role, password_hash, source) VALUES ($1, $2, $3, 'x', 'owner') RETURNING id::text`,
		name, email, role).Scan(&id); err != nil {
		e.t.Fatal(err)
	}
	if !signIn {
		return id, ""
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		e.t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	if _, err := e.pool.Exec(ctx,
		`INSERT INTO sessions (account_id, token_hash, expires_at) VALUES ($1, $2, now() + interval '1 day')`, id, sum[:]); err != nil {
		e.t.Fatal(err)
	}
	return id, auth.CookieName + "=" + base64.RawURLEncoding.EncodeToString(raw)
}

// order seeds one order. status "delivered" is delivered the same day on time
// unless late; "open" is assigned (or waiting with no driver).
func (e *env) order(driver, date, due, status string, late bool) {
	e.t.Helper()
	e.n++
	var d, dueBy *string
	var delivered *time.Time
	if driver != "" {
		d = &driver
	}
	if due != "" {
		dueBy = &due
	}
	st := status
	switch status {
	case "open":
		st = "waiting"
		if driver != "" {
			st = "assigned"
		}
	case "delivered":
		t := at(date, 9, 0)
		delivered = &t
	}
	if _, err := e.pool.Exec(context.Background(), `
		INSERT INTO orders (code, customer, address, driver_id, due_by, date, status, delivered_at, delivered_late)
		VALUES ($1, 'Customer', 'Address', $2::text::uuid, $3::text::time, $4::text::date, $5, $6, $7)`,
		fmt.Sprintf("#%d", e.n), d, dueBy, date, st, delivered, late); err != nil {
		e.t.Fatalf("seed: %v", err)
	}
}

func (e *env) get(path, cookie string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func (e *env) report(week string) reports.Report {
	e.t.Helper()
	path := "/v1/reports/weekly"
	if week != "" {
		path += "?week=" + week
	}
	rec := e.get(path, e.manager)
	if rec.Code != http.StatusOK {
		e.t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		e.t.Errorf("Content-Type %q", ct)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		e.t.Errorf("Cache-Control %q", rec.Header().Get("Cache-Control"))
	}
	var r reports.Report
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		e.t.Fatal(err)
	}
	sum := reports.Totals{}
	for _, d := range r.Drivers {
		sum.Orders += d.Orders
		sum.Delivered += d.Delivered
		sum.Late += d.Late
	}
	if r.NoDriver != nil {
		sum.Orders += r.NoDriver.Orders
		sum.Delivered += r.NoDriver.Delivered
		sum.Late += r.NoDriver.Late
	}
	if sum != r.Totals {
		e.t.Errorf("rows add up to %+v, totals %+v", sum, r.Totals)
	}
	return r
}

var wednesday = at("2026-12-30", 10, 0)

func rateOf(r *int) string {
	if r == nil {
		return "nil"
	}
	return fmt.Sprint(*r)
}

func TestThisWeekIsCountedByTheDatabase(t *testing.T) {
	e := newEnv(t, wednesday)
	p := e.priya
	// SC-1 / SC-11: Priya has 4 (3 delivered, 1 late, 1 open not late); five more delivered, one late.
	e.order(p, "2026-12-28", "09:00", "delivered", false)
	e.order(p, "2026-12-29", "09:00", "delivered", false)
	e.order(p, "2026-12-29", "09:00", "delivered", true)
	e.order(p, "2026-12-30", "15:00", "open", false)
	other, _ := e.account("Minh Tran", "minh@example.com", "driver", false)
	for i := 0; i < 4; i++ {
		e.order(other, "2026-12-28", "09:00", "delivered", false)
	}
	e.order(other, "2026-12-30", "09:00", "delivered", true)
	e.order(other, "2026-12-30", "15:00", "open", false)
	e.order(p, "2026-12-31", "", "open", false) // after today: not counted

	r := e.report("this")
	if r.From != "2026-12-28" || r.To != "2027-01-03" || r.CountedThrough != "2026-12-30" || r.Week != "this" {
		t.Errorf("span %s %s %s", r.From, r.To, r.CountedThrough)
	}
	if r.Totals != (reports.Totals{Orders: 10, Delivered: 8, Late: 2}) {
		t.Errorf("totals %+v", r.Totals)
	}
	if rateOf(r.OnTimeRate) != "75" {
		t.Errorf("rate %s", rateOf(r.OnTimeRate))
	}
	if len(r.Drivers) != 2 || r.Drivers[0].Name != "Minh Tran" || r.Drivers[1].Name != "Priya Nair" {
		t.Fatalf("drivers %+v", r.Drivers)
	}
	pr := r.Drivers[1]
	if pr.Orders != 4 || pr.Delivered != 3 || pr.Late != 1 || rateOf(pr.OnTimeRate) != "67" {
		t.Errorf("Priya %+v rate %s", pr, rateOf(pr.OnTimeRate))
	}
	if len(r.Days) != 3 || r.Days[0] != (reports.Day{Date: "2026-12-28", Delivered: 5, Late: 0}) ||
		r.Days[2] != (reports.Day{Date: "2026-12-30", Delivered: 1, Late: 1}) {
		t.Errorf("days %+v", r.Days)
	}
	if r.NoDriver != nil {
		t.Errorf("noDriver %+v", r.NoDriver)
	}
	if again := e.report(""); again.Totals != r.Totals {
		t.Errorf("default week differs: %+v", again.Totals)
	}
}

func TestAnOpenLateOrderIsLateAndDriverlessOrdersHaveTheirRow(t *testing.T) {
	e := newEnv(t, wednesday)
	e.order(e.priya, "2026-12-30", "09:00", "open", false) // due 09:00 + 10 grace, now 10:00: late
	for i := 0; i < 3; i++ {
		e.order("", "2026-12-29", "", "open", false)
	}
	r := e.report("this")
	if r.Totals.Late != 1 || r.Drivers[0].Late != 1 {
		t.Errorf("late %+v %+v", r.Totals, r.Drivers)
	}
	if r.NoDriver == nil || r.NoDriver.Orders != 3 || r.NoDriver.Delivered != 0 {
		t.Errorf("noDriver %+v", r.NoDriver)
	}
}

func TestTheWeekIsCutByOrderDate(t *testing.T) {
	e := newEnv(t, wednesday)
	// SC-12: dated Sunday 27 Dec, delivered on Monday 28 Dec.
	id := e.priya
	e.n++
	if _, err := e.pool.Exec(context.Background(), `
		INSERT INTO orders (code, customer, address, driver_id, date, status, delivered_at, delivered_late)
		VALUES ('#sun', 'C', 'A', $1::text::uuid, '2026-12-27', 'delivered', $2, false)`, id, at("2026-12-28", 9, 0)); err != nil {
		t.Fatal(err)
	}
	last := e.report("last")
	if last.From != "2026-12-21" || last.To != "2026-12-27" || last.CountedThrough != "2026-12-27" {
		t.Errorf("last span %s %s %s", last.From, last.To, last.CountedThrough)
	}
	if last.Totals.Orders != 1 || last.Totals.Delivered != 1 || len(last.Days) != 1 || last.Days[0].Date != "2026-12-27" || last.Days[0].Delivered != 1 {
		t.Errorf("last %+v %+v", last.Totals, last.Days)
	}
	if this := e.report("this"); this.Totals.Orders != 0 || this.Totals.Delivered != 0 {
		t.Errorf("this %+v", this.Totals)
	}
}

func TestAWeekOf150OrdersIsCountedInFull(t *testing.T) {
	e := newEnv(t, wednesday)
	if _, err := e.pool.Exec(context.Background(), `
		INSERT INTO orders (code, customer, address, driver_id, date, status, delivered_at)
		SELECT 'L' || g, 'C', 'A', $1::text::uuid, '2026-12-21'::date + (g % 7), 'delivered', $2
		FROM generate_series(1, 150) g`, e.priya, at("2026-12-22", 9, 0)); err != nil {
		t.Fatal(err)
	}
	if r := e.report("last"); r.Totals.Orders != 150 {
		t.Errorf("orders %d", r.Totals.Orders)
	}
}

func TestAnEmptyWeekIsAnswered(t *testing.T) {
	e := newEnv(t, wednesday)
	e.account("Minh Tran", "minh@example.com", "driver", false)
	rec := e.get("/v1/reports/weekly?week=this", e.manager)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	for _, want := range []string{`"onTimeRate":null`, `"days":[]`, `"noDriver":null`, `"totals":{"orders":0,"delivered":0,"late":0}`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("body lacks %s: %s", want, rec.Body)
		}
	}
	r := e.report("this")
	if len(r.Drivers) != 2 || r.Drivers[0].Orders != 0 || r.Drivers[0].OnTimeRate != nil {
		t.Errorf("drivers %+v", r.Drivers)
	}
}

func TestOnlyAManagerReadsTheReportAndWeekIsChecked(t *testing.T) {
	e := newEnv(t, wednesday)
	e.order(e.priya, "2026-12-29", "09:00", "delivered", false)
	if rec := e.get("/v1/reports/weekly", ""); rec.Code != http.StatusUnauthorized || strings.Contains(rec.Body.String(), "totals") {
		t.Errorf("no session: %d %s", rec.Code, rec.Body)
	}
	rec := e.get("/v1/reports/weekly?week=last", e.driver)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"PERMISSION_DENIED"`) || strings.Contains(rec.Body.String(), "totals") {
		t.Errorf("driver: %d %s", rec.Code, rec.Body)
	}
	for _, q := range []string{"week=next", "week=", "week=THIS", "week=this&week=last"} {
		rec := e.get("/v1/reports/weekly?"+q, e.manager)
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), `"field":"week"`) ||
			!strings.Contains(rec.Body.String(), `"VALIDATION_FAILED"`) {
			t.Errorf("%s: %d %s", q, rec.Code, rec.Body)
		}
	}
	rec = e.get("/v1/reports/weekly?from=2026-12-01", e.manager)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"UNKNOWN_PARAMETER"`) {
		t.Errorf("parameter: %d %s", rec.Code, rec.Body)
	}
}

func TestTheReportAgreesWithTheTodayBoard(t *testing.T) {
	e := newEnv(t, wednesday)
	p := e.priya
	e.order(p, "2026-12-28", "09:00", "delivered", false)
	e.order(p, "2026-12-28", "09:00", "delivered", false)
	e.order(p, "2026-12-29", "09:00", "delivered", true)
	e.order(p, "2026-12-29", "09:00", "delivered", false)
	e.order(p, "2026-12-30", "09:00", "open", false)
	e.order(p, "2026-12-30", "15:00", "open", false)

	r := e.report("this")
	rec := e.get("/v1/board/today", e.manager)
	var b board.View
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	if rateOf(r.OnTimeRate) != rateOf(b.OnTimeRate) {
		t.Errorf("rate %s vs %s", rateOf(r.OnTimeRate), rateOf(b.OnTimeRate))
	}
	if len(r.Days) != len(b.WeekChart) {
		t.Fatalf("days %+v vs %+v", r.Days, b.WeekChart)
	}
	for i, d := range r.Days {
		if d != reports.Day(b.WeekChart[i]) {
			t.Errorf("day %d: %+v vs %+v", i, d, b.WeekChart[i])
		}
	}
}

func TestTenThousandOrdersAnswerUnderHalfASecond(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	e := newEnv(t, wednesday)
	if _, err := e.pool.Exec(context.Background(), `
		INSERT INTO orders (code, customer, address, driver_id, date, status, delivered_at)
		SELECT '#' || (1000 + g), 'C', 'A', $1::text::uuid, '2026-12-30'::date - (g % 100), 'delivered', $2
		FROM generate_series(1, 10000) g`, e.priya, at("2026-01-02", 8, 0)); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	r := e.report("this")
	if took := time.Since(start); took > 500*time.Millisecond {
		t.Errorf("the read took %s", took)
	}
	if r.Totals.Orders == 0 {
		t.Error("nothing counted")
	}
}

func TestARefusedDatabaseIsUnavailableNotInternal(t *testing.T) {
	e := newEnv(t, wednesday)
	e.pool.Close()
	rec := e.get("/v1/reports/weekly", e.manager)
	// A closed pool cannot even read the session: the gate answers, never a 200.
	if rec.Code == http.StatusOK {
		t.Errorf("answered 200 on a closed pool: %s", rec.Body)
	}
}

func TestSpanOnTheBusinessCalendar(t *testing.T) {
	for _, c := range []struct {
		now, week, from, to, through string
	}{
		{"2026-12-28", "this", "2026-12-28", "2027-01-03", "2026-12-28"}, // Monday
		{"2027-01-03", "this", "2026-12-28", "2027-01-03", "2027-01-03"}, // Sunday
		{"2026-12-30", "last", "2026-12-21", "2026-12-27", "2026-12-27"},
	} {
		from, to, through := reports.Span(at(c.now, 0, 30), c.week)
		if from != c.from || to != c.to || through != c.through {
			t.Errorf("%s %s: %s %s %s", c.now, c.week, from, to, through)
		}
	}
}
