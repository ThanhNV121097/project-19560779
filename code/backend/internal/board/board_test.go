package board_test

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
	"github.com/ThanhNV121097/project-19560779/backend/internal/orders"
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
	schema := fmt.Sprintf("board_test_%d", time.Now().UnixNano())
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

// env is a server on a fresh database with a manager and a driver signed in.
type env struct {
	t       *testing.T
	pool    *pgxpool.Pool
	h       http.Handler
	manager string
	driver  string
	drivers []string
}

func at(day string, h, m int) time.Time {
	t, err := bizclock.At(day, fmt.Sprintf("%02d:%02d", h, m))
	if err != nil {
		panic(err)
	}
	return t
}

func newEnv(t *testing.T, now time.Time) *env {
	t.Helper()
	pool := testPool(t)
	if _, err := auth.New(pool); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	board.Mount(mux, pool, auth.RequireRole("manager"), func() time.Time { return now })
	e := &env{t: t, pool: pool, h: mux}
	_, e.manager = e.account("Maya Manager", "maya@example.com", "manager", true)
	var id string
	id, e.driver = e.account("Priya Nair", "priya@example.com", "driver", true)
	e.drivers = []string{id}
	return e
}

// account inserts an account and, when signIn, a session for it; it returns the
// id and the cookie header.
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

func (e *env) extraDriver(name string) string {
	id, _ := e.account(name, strings.ToLower(strings.ReplaceAll(name, " ", "."))+"@example.com", "driver", false)
	e.drivers = append(e.drivers, id)
	return id
}

type seed struct {
	code      string
	driver    string
	due       string
	date      string
	status    string
	delivered time.Time
	late      bool
}

func (e *env) order(s seed) {
	e.t.Helper()
	var driver, due *string
	if s.driver != "" {
		driver = &s.driver
	}
	if s.due != "" {
		due = &s.due
	}
	var delivered *time.Time
	if !s.delivered.IsZero() {
		delivered = &s.delivered
	}
	if _, err := e.pool.Exec(context.Background(), `
		INSERT INTO orders (code, customer, address, driver_id, due_by, date, status, delivered_at, delivered_late)
		VALUES ($1, 'Customer', 'Address', $2::text::uuid, $3::text::time, $4::text::date, $5, $6, $7)`,
		s.code, driver, due, s.date, s.status, delivered, s.late); err != nil {
		e.t.Fatalf("seed %s: %v", s.code, err)
	}
}

func (e *env) do(method, path, cookie, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func (e *env) today() board.View {
	e.t.Helper()
	rec := e.do(http.MethodGet, "/v1/board/today", e.manager, "")
	if rec.Code != http.StatusOK {
		e.t.Fatalf("today: %d %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		e.t.Errorf("Cache-Control %q", rec.Header().Get("Cache-Control"))
	}
	var v board.View
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		e.t.Fatal(err)
	}
	return v
}

func find(v board.View, code string) *board.Order {
	for i := range v.Orders {
		if v.Orders[i].Code == code {
			return &v.Orders[i]
		}
	}
	return nil
}

const today = "2026-12-31"

func TestTheViewCountsExactlyTheOrdersItLists(t *testing.T) {
	e := newEnv(t, at(today, 10, 11))
	d1 := e.drivers[0]
	d2 := e.extraDriver("Jonah Reyes")
	e.extraDriver("Idle Driver")

	e.order(seed{code: "#1", driver: d1, due: "10:00", date: today, status: "assigned"})                                       // late, +11
	e.order(seed{code: "#2", driver: d2, due: "15:00", date: today, status: "assigned"})                                       // not late
	e.order(seed{code: "#3", date: today, status: "waiting"})                                                                  // waiting, no time
	e.order(seed{code: "#4", driver: d1, due: "09:30", date: today, status: "delivered", delivered: at(today, 9, 0)})          // delivered today
	e.order(seed{code: "#5", driver: d2, due: "09:30", date: today, status: "delivered", delivered: at(today, 9, 10)})         // delivered today
	e.order(seed{code: "#6", driver: d2, date: "2026-12-30", status: "assigned"})                                              // yesterday, open: late
	e.order(seed{code: "#7", driver: d1, date: "2026-12-30", status: "delivered", delivered: at("2026-12-30", 15, 0)})        // delivered yesterday: not listed
	e.order(seed{code: "#8", driver: d1, date: "2027-01-01", status: "assigned"})                                              // tomorrow: not listed
	e.order(seed{code: "#9", driver: d1, date: "2026-12-30", status: "delivered", delivered: at(today, 8, 0), late: true})     // yesterday's, delivered today

	v := e.today()
	if v.Today != today || v.WeekStart != "2026-12-28" {
		t.Errorf("today %s weekStart %s", v.Today, v.WeekStart)
	}
	want := board.Figures{Total: 7, Delivered: 3, Open: 4, Assigned: 3, NoDriver: 1, LateNow: 2}
	if v.Figures != want {
		t.Errorf("figures %+v, want %+v", v.Figures, want)
	}
	for _, code := range []string{"#7", "#8"} {
		if find(v, code) != nil {
			t.Errorf("%s must not be listed", code)
		}
	}
	if o := find(v, "#1"); o == nil || o.Late != "overdue" || o.MinutesPast == nil || *o.MinutesPast != 11 {
		t.Errorf("#1: %+v", o)
	}
	if o := find(v, "#6"); o == nil || o.Late != "overdue" || o.MinutesPast != nil {
		t.Errorf("#6 (yesterday, open) is late with no figure: %+v", o)
	}
	if o := find(v, "#2"); o == nil || o.Late != "ok" || o.DriverName == nil || *o.DriverName != "Jonah Reyes" {
		t.Errorf("#2: %+v", o)
	}
	// SC-21: delivered today though dated yesterday: listed, delivered late, and not counted late now.
	if o := find(v, "#9"); o == nil || o.Status != "delivered" || o.Late != "overdue" || o.MinutesPast != nil {
		t.Errorf("#9: %+v", o)
	}
	if o := find(v, "#4"); o == nil || o.Late != "ok" {
		t.Errorf("#4: %+v", o)
	}

	if len(v.Drivers) != 3 {
		t.Fatalf("%d drivers, want 3", len(v.Drivers))
	}
	byName := map[string]board.Driver{}
	for _, d := range v.Drivers {
		byName[d.Name] = d
	}
	if d := byName["Idle Driver"]; d.Open != 0 || d.Delivered != 0 || len(d.OrderIDs) != 0 || d.OrderIDs == nil {
		t.Errorf("idle driver: %+v", d)
	}
	if d := byName["Priya Nair"]; d.Open != 1 || d.Delivered != 2 || len(d.OrderIDs) != 3 {
		t.Errorf("Priya: %+v", d)
	}
	d := byName["Jonah Reyes"]
	if d.Open != 2 || d.Delivered != 1 || len(d.OrderIDs) != 3 {
		t.Fatalf("Jonah: %+v", d)
	}
	// Open stops first, the earlier date before the later; delivered ones last.
	codes := []string{}
	for _, id := range d.OrderIDs {
		for _, o := range v.Orders {
			if o.ID == id {
				codes = append(codes, o.Code)
			}
		}
	}
	if strings.Join(codes, ",") != "#6,#2,#5" {
		t.Errorf("Jonah's stops %v, want #6,#2,#5", codes)
	}
	// The list is by date, then limit, then code.
	order := []string{}
	for _, o := range v.Orders {
		order = append(order, o.Code)
	}
	if strings.Join(order, ",") != "#6,#9,#4,#5,#1,#2,#3" {
		t.Errorf("list order %v", order)
	}
}

func TestTheChartsAreByOrderDateAndTheRateIsThisWeeksOnTimeShare(t *testing.T) {
	e := newEnv(t, at(today, 10, 11))
	d := e.drivers[0]
	n := 0
	deliver := func(date string, late bool) {
		n++
		e.order(seed{code: fmt.Sprintf("#%d", 100+n), driver: d, date: date, status: "delivered", delivered: at(date, 12, 0), late: late})
	}
	for day := 10; day <= 21; day++ { // twelve different days
		deliver(fmt.Sprintf("2026-12-%02d", day), false)
	}
	for i := 0; i < 6; i++ {
		deliver("2026-12-28", false)
	}
	deliver("2026-12-29", true)
	deliver("2026-12-29", true)
	e.order(seed{code: "#900", driver: d, date: "2027-01-01", status: "assigned"}) // tomorrow: in no chart

	v := e.today()
	if len(v.LineChart) != 9 || v.LineChart[0].Date != "2026-12-15" || v.LineChart[8].Date != "2026-12-29" {
		t.Fatalf("line chart %+v", v.LineChart)
	}
	if len(v.WeekChart) != 2 || v.WeekChart[0] != (board.Day{Date: "2026-12-28", Delivered: 6, Late: 0}) ||
		v.WeekChart[1] != (board.Day{Date: "2026-12-29", Delivered: 2, Late: 2}) {
		t.Errorf("week chart %+v", v.WeekChart)
	}
	if v.OnTimeRate == nil || *v.OnTimeRate != 75 {
		t.Errorf("rate %v, want 75", v.OnTimeRate)
	}
}

func TestAnEarlierDatedOrderDeliveredOnMondayCountsOnMondayOnly(t *testing.T) {
	// SC-22: dated Sunday 27 Dec, delivered Monday 28 Dec.
	e := newEnv(t, at("2026-12-28", 10, 0))
	e.order(seed{code: "#1", driver: e.drivers[0], date: "2026-12-27", status: "delivered", delivered: at("2026-12-28", 9, 0)})
	v := e.today()
	if find(v, "#1") == nil || v.Figures.Delivered != 1 || v.Figures.Total != 1 {
		t.Errorf("figures %+v", v.Figures)
	}
	if len(v.WeekChart) != 0 || v.OnTimeRate != nil {
		t.Errorf("week chart %+v, rate %v", v.WeekChart, v.OnTimeRate)
	}
	if len(v.LineChart) != 1 || v.LineChart[0].Date != "2026-12-27" {
		t.Errorf("line chart %+v", v.LineChart)
	}
}

func TestAnEmptyDayIsAnswered(t *testing.T) {
	e := newEnv(t, at(today, 10, 11))
	rec := e.do(http.MethodGet, "/v1/board/today", e.manager, "")
	body := rec.Body.String()
	for _, want := range []string{`"orders":[]`, `"lineChart":[]`, `"weekChart":[]`, `"onTimeRate":null`, `"orderIds":[]`} {
		if !strings.Contains(body, want) {
			t.Errorf("body lacks %s: %s", want, body)
		}
	}
}

func TestOnlyAManagerReadsTheBoard(t *testing.T) {
	e := newEnv(t, at(today, 10, 11))
	if rec := e.do(http.MethodGet, "/v1/board/today", "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("no session: %d", rec.Code)
	}
	rec := e.do(http.MethodGet, "/v1/board/today", e.driver, "")
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"PERMISSION_DENIED"`) {
		t.Errorf("driver: %d %s", rec.Code, rec.Body)
	}
	rec = e.do(http.MethodGet, "/v1/board/today?day=2026-01-01", e.manager, "")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"UNKNOWN_PARAMETER"`) {
		t.Errorf("parameter: %d %s", rec.Code, rec.Body)
	}
}

func TestTheBrowsersClockDecidesNothing(t *testing.T) {
	e := newEnv(t, at(today, 10, 11))
	e.order(seed{code: "#1", driver: e.drivers[0], due: "10:00", date: today, status: "assigned"})
	read := func(extra map[string]string) string {
		req := httptest.NewRequest(http.MethodGet, "/v1/board/today", nil)
		req.Header.Set("Cookie", e.manager)
		for k, v := range extra {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		return rec.Body.String()
	}
	plain := read(nil)
	skewed := read(map[string]string{"Date": time.Now().Add(2 * time.Hour).UTC().Format(http.TimeFormat), "X-Time": "08:00"})
	if plain != skewed {
		t.Error("a header moved the clock")
	}
}

func TestRaisingTheGraceChangesTheNextRead(t *testing.T) {
	// SC-9 and SC-10: due 10:00 at 10:15 is late with grace 10, not with 20;
	// an order delivered late stays delivered late.
	e := newEnv(t, at(today, 10, 15))
	d := e.drivers[0]
	e.order(seed{code: "#1", driver: d, due: "10:00", date: today, status: "assigned"})
	e.order(seed{code: "#2", driver: d, due: "09:00", date: today, status: "delivered", delivered: at(today, 9, 30), late: true})
	if o := find(e.today(), "#1"); o.Late != "overdue" {
		t.Fatalf("before: %+v", o)
	}
	rec := e.do(http.MethodPut, "/v1/settings/rules", e.manager, `{"graceMinutes": 20}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"graceMinutes":20`) {
		t.Fatalf("put: %d %s", rec.Code, rec.Body)
	}
	v := e.today()
	if o := find(v, "#1"); o.Late != "ok" || o.MinutesPast != nil || v.Figures.LateNow != 0 {
		t.Errorf("after: %+v %+v", o, v.Figures)
	}
	if o := find(v, "#2"); o.Late != "overdue" {
		t.Errorf("a delivered-late order was rewritten: %+v", o)
	}
}

func TestTheRuleIsReadByAnyoneAndWrittenByTheManagerOnly(t *testing.T) {
	e := newEnv(t, at(today, 10, 11))
	rec := e.do(http.MethodGet, "/v1/settings/rules", "", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"dayCutoff":"18:00"`) ||
		!strings.Contains(rec.Body.String(), `"orderIntake":"Typed in by the manager"`) {
		t.Errorf("rules: %d %s", rec.Code, rec.Body)
	}
	rec = e.do(http.MethodGet, "/v1/settings", "", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"total":1`) {
		t.Errorf("list: %d %s", rec.Code, rec.Body)
	}
	if rec := e.do(http.MethodGet, "/v1/settings/other", "", ""); rec.Code != http.StatusNotFound {
		t.Errorf("other id: %d", rec.Code)
	}
	if rec := e.do(http.MethodGet, "/v1/settings?sort=x", "", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("unknown parameter: %d", rec.Code)
	}
	body := `{"graceMinutes": 20}`
	if rec := e.do(http.MethodPut, "/v1/settings/rules", "", body); rec.Code != http.StatusUnauthorized {
		t.Errorf("no session: %d", rec.Code)
	}
	if rec := e.do(http.MethodPut, "/v1/settings/rules", e.driver, body); rec.Code != http.StatusForbidden {
		t.Errorf("driver: %d", rec.Code)
	}
	for _, c := range []struct{ method, path, cookie string }{
		{http.MethodPost, "/v1/settings", ""},
		{http.MethodDelete, "/v1/settings/rules", ""},
	} {
		if rec := e.do(c.method, c.path, c.cookie, ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s with no session: %d", c.method, c.path, rec.Code)
		}
		if rec := e.do(c.method, c.path, e.driver, ""); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s as a driver: %d", c.method, c.path, rec.Code)
		}
		rec := e.do(c.method, c.path, e.manager, "")
		if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, PUT" {
			t.Errorf("%s %s as the manager: %d Allow %q", c.method, c.path, rec.Code, rec.Header().Get("Allow"))
		}
	}
}

func TestTheRuleWriteRefusesWhatIsNotARule(t *testing.T) {
	e := newEnv(t, at(today, 10, 11))
	cases := []struct {
		name, body, field, code string
		status                  int
	}{
		{"grace over 240", `{"graceMinutes": 241}`, "graceMinutes", "OUT_OF_RANGE", 422},
		{"grace below 0", `{"graceMinutes": -1}`, "graceMinutes", "OUT_OF_RANGE", 422},
		{"grace not whole", `{"graceMinutes": 5.5}`, "graceMinutes", "NOT_A_WHOLE_NUMBER", 422},
		{"grace a string", `{"graceMinutes": "10"}`, "graceMinutes", "INVALID_TYPE", 422},
		{"grace null", `{"graceMinutes": null}`, "graceMinutes", "REQUIRED", 422},
		{"cut-off 25:00", `{"dayCutoff": "25:00"}`, "dayCutoff", "INVALID_FORMAT", 422},
		{"cut-off with seconds", `{"dayCutoff": "18:00:00"}`, "dayCutoff", "INVALID_FORMAT", 422},
		{"cut-off empty", `{"dayCutoff": ""}`, "dayCutoff", "REQUIRED", 422},
		{"intake over 80", `{"orderIntake": "` + strings.Repeat("x", 81) + `"}`, "orderIntake", "TOO_LONG", 422},
		{"unknown key", `{"timeZone": "UTC"}`, "timeZone", "UNKNOWN_FIELD", 422},
	}
	for _, c := range cases {
		rec := e.do(http.MethodPut, "/v1/settings/rules", e.manager, c.body)
		if rec.Code != c.status || !strings.Contains(rec.Body.String(), `"field":"`+c.field+`"`) ||
			!strings.Contains(rec.Body.String(), `"`+c.code+`"`) {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body)
		}
	}
	for _, c := range []struct{ name, body string }{
		{"not JSON", `nope`}, {"an array", `[1]`}, {"null", `null`}, {"two objects", `{} {}`},
	} {
		if rec := e.do(http.MethodPut, "/v1/settings/rules", e.manager, c.body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", c.name, rec.Code)
		}
	}
	if rec := e.do(http.MethodPut, "/v1/settings/other", e.manager, `{}`); rec.Code != http.StatusNotFound {
		t.Errorf("other id: %d", rec.Code)
	}

	// Nothing above was saved; both bounds are accepted; an empty object changes nothing.
	if rec := e.do(http.MethodGet, "/v1/settings/rules", "", ""); !strings.Contains(rec.Body.String(), `"graceMinutes":10`) {
		t.Errorf("a refused write changed the rule: %s", rec.Body)
	}
	for _, grace := range []string{"0", "240", "10.0"} {
		if rec := e.do(http.MethodPut, "/v1/settings/rules", e.manager, `{"graceMinutes": `+grace+`}`); rec.Code != http.StatusOK {
			t.Errorf("grace %s: %d %s", grace, rec.Code, rec.Body)
		}
	}
	rec := e.do(http.MethodPut, "/v1/settings/rules", e.manager, `{"id":"rules","dayCutoff":"17:30","orderIntake":"  From the shop  ","updated_at":"x"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"dayCutoff":"17:30"`) ||
		!strings.Contains(rec.Body.String(), `"orderIntake":"From the shop"`) || !strings.Contains(rec.Body.String(), `"graceMinutes":10`) {
		t.Errorf("full write: %d %s", rec.Code, rec.Body)
	}
	if rec := e.do(http.MethodPut, "/v1/settings/rules", e.manager, `{}`); rec.Code != http.StatusOK {
		t.Errorf("empty object: %d", rec.Code)
	}
}

func TestTenThousandOrdersAnswerUnderHalfASecond(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	e := newEnv(t, at(today, 10, 11))
	d := e.drivers[0]
	if _, err := e.pool.Exec(context.Background(), `
		INSERT INTO orders (code, customer, address, driver_id, date, status, delivered_at)
		SELECT '#' || (1000 + g), 'Customer', 'Address', $1::text::uuid,
		       ($2::text::date - (g % 400)::integer), 'delivered', $3
		FROM generate_series(1, 10000) g`, d, today, at("2026-01-02", 8, 0)); err != nil {
		t.Fatal(err)
	}
	e.order(seed{code: "#1", driver: d, due: "10:00", date: today, status: "assigned"})
	start := time.Now()
	e.today()
	if took := time.Since(start); took > 500*time.Millisecond {
		t.Errorf("the view took %s", took)
	}
}

func TestTheSQLRuleAgreesWithTheGoRule(t *testing.T) {
	pool := testPool(t)
	type fixture struct {
		date, due          string
		now, grace, cutoff int
	}
	var cases []fixture
	for _, date := range []string{"2026-12-30", today, "2027-01-01"} {
		for _, due := range []string{"", "00:00", "10:00", "23:50"} {
			for _, now := range []int{0, 1, 599, 600, 609, 610, 611, 1079, 1080, 1081, 1439} {
				for _, grace := range []int{0, 10, 240} {
					for _, cutoff := range []int{0, 1080} {
						cases = append(cases, fixture{date, due, now, grace, cutoff})
					}
				}
			}
		}
	}
	for _, c := range cases {
		var dueMin *int
		var due *string
		if c.due != "" {
			m, ok := orders.ParseMinutes(c.due)
			if !ok {
				t.Fatal(c.due)
			}
			dueMin, due = &m, &c.due
		}
		want, _ := orders.Evaluate(c.date, dueMin, today, c.now, orders.Rules{GraceMinutes: c.grace, CutoffMin: c.cutoff})
		var got bool
		if err := pool.QueryRow(context.Background(),
			`SELECT is_open_late($1::text::date, $2::text::time, $3::text::date, $4::integer, $5::integer, $6::integer)`,
			c.date, due, today, c.now, c.grace, c.cutoff).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("%+v: SQL says %v, Go says %v", c, got, want)
		}
	}
}

func TestValidateRulesListsEveryWrongFieldInOrder(t *testing.T) {
	var body map[string]json.RawMessage
	if err := json.Unmarshal([]byte(`{"zeta":1,"orderIntake":7,"dayCutoff":"9:00","graceMinutes":300,"alpha":2,"id":"rules"}`), &body); err != nil {
		t.Fatal(err)
	}
	_, bad := board.ValidateRules(body)
	got := []string{}
	for _, d := range bad {
		got = append(got, d.Field+":"+d.Code)
	}
	want := "graceMinutes:OUT_OF_RANGE,dayCutoff:INVALID_FORMAT,orderIntake:INVALID_TYPE,alpha:UNKNOWN_FIELD,zeta:UNKNOWN_FIELD"
	if strings.Join(got, ",") != want {
		t.Errorf("got %v\nwant %s", got, want)
	}
}
