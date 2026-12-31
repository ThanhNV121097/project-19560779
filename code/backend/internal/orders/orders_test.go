package orders

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-19560779/backend/internal/dbx"
	"github.com/ThanhNV121097/project-19560779/backend/migrations"
)

type env struct {
	pool *pgxpool.Pool
	h    http.Handler
	svc  *Service
}

// at is the business's wall clock on the day the tests are written for.
func at(day, hhmm string) time.Time {
	t, err := bizclock.At(day, hhmm)
	if err != nil {
		panic(err)
	}
	return t
}

// setup migrates a schema of its own (packages test at once), mounts the order
// routes and pins the clock at 09:00 on 2026-12-31. It skips without
// TEST_DATABASE_URL.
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
	schema := "orders_test_" + hex.EncodeToString(b[:])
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
	if _, err := pool.Exec(ctx, `INSERT INTO settings (id) VALUES ('rules')`); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.New(pool); err != nil {
		t.Fatal(err)
	}
	svc := New(pool)
	svc.clock = func() time.Time { return at("2026-12-31", "09:00") }
	mux := http.NewServeMux()
	svc.Mount(mux)
	// GET /v1/orders/{id} is the driver handler's, as in main.go.
	NewDriver(pool, svc.clock).Mount(mux)
	return &env{pool: pool, svc: svc, h: apikit.RequestID(apikit.PathGuard(mux))}
}

func (e *env) account(t *testing.T, name, role string) string {
	t.Helper()
	var id string
	email := strings.ToLower(strings.ReplaceAll(name, " ", ".")) + "@demo.example.com"
	err := e.pool.QueryRow(context.Background(),
		`INSERT INTO accounts (name, email, role, source) VALUES ($1, $2, $3, 'demo') RETURNING id::text`,
		name, email, role).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (e *env) login(t *testing.T, id string) *http.Cookie {
	t.Helper()
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	sum := sha256.Sum256(raw)
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO sessions (account_id, token_hash, expires_at) VALUES ($1, $2, now() + interval '1 day')`, id, sum[:]); err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: auth.CookieName, Value: base64.RawURLEncoding.EncodeToString(raw)}
}

// seeded is one order written straight into the table.
type seeded struct {
	code, customer, address, date string
	due, driver                   *string
	deliveredAt                   *time.Time
	deliveredLate                 bool
}

func ptr[T any](v T) *T { return &v }

func (e *env) order(t *testing.T, o seeded) string {
	t.Helper()
	if o.customer == "" {
		o.customer = "Customer " + o.code
	}
	if o.address == "" {
		o.address = "1 Test Road"
	}
	status := StatusAssigned
	switch {
	case o.driver == nil:
		status = StatusWaiting
	case o.deliveredAt != nil:
		status = StatusDelivered
	}
	var id string
	err := e.pool.QueryRow(context.Background(), `INSERT INTO orders
		(code, customer, address, date, due_by, driver_id, status, delivered_at, delivered_late)
		VALUES ($1, $2, $3, $4::text::date, $5::text::time, $6::text::uuid, $7, $8, $9) RETURNING id::text`,
		o.code, o.customer, o.address, o.date, o.due, o.driver, status, o.deliveredAt, o.deliveredLate).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (e *env) do(method, path, body string, c *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func object(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("not JSON: %q", rec.Body.String())
	}
	return m
}

func want(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d, want %d: %s", rec.Code, status, rec.Body.String())
	}
}

// refusal checks an error answer and returns its first detail's field and code.
func refusal(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) (field, detailCode string) {
	t.Helper()
	want(t, rec, status)
	e, _ := object(t, rec)["error"].(map[string]any)
	if e == nil || e["code"] != code {
		t.Fatalf("error %s, want %s", rec.Body.String(), code)
	}
	if ds, _ := e["details"].([]any); len(ds) > 0 {
		d, _ := ds[0].(map[string]any)
		field, _ = d["field"].(string)
		detailCode, _ = d["code"].(string)
	}
	return field, detailCode
}

func list(t *testing.T, e *env, path string, c *http.Cookie) (items []map[string]any, total int) {
	t.Helper()
	rec := e.do("GET", path, "", c)
	want(t, rec, 200)
	body := object(t, rec)
	for _, it := range body["items"].([]any) {
		items = append(items, it.(map[string]any))
	}
	return items, int(body["total"].(float64))
}

func (e *env) count(t *testing.T) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM orders`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestTheListPagesFiltersAndSortsAcrossEveryPage(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	priya, sam := e.account(t, "Priya Nair", "driver"), e.account(t, "Sam Whitfield", "driver")
	for i := 1; i <= 45; i++ {
		o := seeded{code: fmt.Sprintf("#%d", 1000+i), customer: fmt.Sprintf("Customer %02d", i), date: "2026-12-31"}
		switch i % 3 {
		case 0:
			o.driver = &priya
		case 1:
			o.driver = &sam
		}
		e.order(t, o)
	}

	for page, rows := range map[int]int{1: 20, 2: 20, 3: 5, 4: 0} {
		items, total := list(t, e, fmt.Sprintf("/v1/orders?page=%d&limit=20", page), manager)
		if len(items) != rows || total != 45 {
			t.Errorf("page %d: %d rows of %d, want %d of 45", page, len(items), total, rows)
		}
	}
	if items, total := list(t, e, "/v1/orders?q=1009", manager); total != 1 || items[0]["code"] != "#1009" {
		t.Errorf("search 1009: %v of %d", items, total)
	}
	if items, _ := list(t, e, "/v1/orders?sort=customer&limit=5", manager); items[0]["customer"] != "Customer 01" {
		t.Errorf("sort customer: %v", items[0]["customer"])
	}
	if items, _ := list(t, e, "/v1/orders?sort=-customer&limit=5", manager); items[0]["customer"] != "Customer 45" {
		t.Errorf("sort -customer: %v", items[0]["customer"])
	}
	if items, _ := list(t, e, "/v1/orders?sort=-code&limit=5", manager); items[0]["code"] != "#1045" {
		t.Errorf("sort -code: %v", items[0]["code"])
	}
	items, total := list(t, e, "/v1/orders?driverId="+priya+"&limit=100", manager)
	if total != 15 || len(items) != 15 {
		t.Errorf("Priya's orders: %d of %d", len(items), total)
	}
	for _, it := range items {
		if it["driverName"] != "Priya Nair" || it["status"] != "assigned" {
			t.Errorf("row %v", it)
		}
	}
	if _, total := list(t, e, "/v1/orders?status=waiting", manager); total != 15 {
		t.Errorf("no driver: %d", total)
	}
	if _, total := list(t, e, "/v1/orders?driverId="+priya+"&driverId="+sam, manager); total != 30 {
		t.Errorf("two drivers: %d", total)
	}
	if _, total := list(t, e, "/v1/orders?status=waiting&driverId="+priya, manager); total != 0 {
		t.Errorf("filters combine with AND: %d", total)
	}
	if _, total := list(t, e, "/v1/orders?code=%231003&date=2026-12-31", manager); total != 1 {
		t.Errorf("exact code: %d", total)
	}
	if rec := e.do("GET", "/v1/orders?limit=1000", "", manager); object(t, rec)["limit"] != float64(100) {
		t.Errorf("limit is held at 100: %s", rec.Body.String())
	}
	if rec := e.do("GET", "/v1/orders", "", manager); rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Errorf("content type %q", rec.Header().Get("Content-Type"))
	}

	driver := e.login(t, priya)
	refusal(t, e.do("GET", "/v1/orders", "", driver), 403, "PERMISSION_DENIED")
	refusal(t, e.do("GET", "/v1/orders", "", nil), 401, "UNAUTHENTICATED")
	for path, status := range map[string]int{
		"/v1/orders?colour=red": 400, "/v1/orders?page=0": 422, "/v1/orders?limit=x": 422,
		"/v1/orders?status=lost": 422, "/v1/orders?sort=password": 422, "/v1/orders?date=2026-02-30": 422,
		"/v1/orders?driverId=nope": 422, "/v1/orders?dueBy=25:99": 422, "/v1/orders?late=maybe": 422,
	} {
		if rec := e.do("GET", path, "", manager); rec.Code != status {
			t.Errorf("%s: %d, want %d", path, rec.Code, status)
		}
	}
}

func TestSearchIgnoresCaseAndAccentsAndTakesWildcardsLiterally(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	e.order(t, seeded{code: "#1120", customer: "Café Lumière", address: "5 Rue des Pins", date: "2026-12-31"})
	e.order(t, seeded{code: "#1121", customer: "Other Ltd", address: "9 Mill Road", date: "2026-12-31"})
	for q, total := range map[string]int{
		"CAFE+LUMIERE": 1, "rue+des+pins": 1, "%25": 0, "_": 0, "+++": 2, "1121": 1, "nobody": 0,
	} {
		if _, got := list(t, e, "/v1/orders?q="+q, manager); got != total {
			t.Errorf("q=%s: %d, want %d", q, got, total)
		}
	}
	if _, got := list(t, e, "/v1/orders?q=lane&search=address", manager); got != 0 {
		t.Errorf("search=address: %d", got)
	}
	if _, got := list(t, e, "/v1/orders?q=pins&search=customer", manager); got != 0 {
		t.Errorf("search=customer must not read the address: %d", got)
	}
}

func TestTheLateFlagAndTheDeliveredOnFilter(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	priya := e.account(t, "Priya Nair", "driver")
	e.order(t, seeded{code: "#1", date: "2026-12-31", due: ptr("08:00"), driver: &priya})
	e.order(t, seeded{code: "#2", date: "2026-12-31", due: ptr("10:00"), driver: &priya})
	e.order(t, seeded{code: "#3", date: "2026-12-30", driver: &priya})
	e.order(t, seeded{code: "#4", date: "2027-01-01", driver: &priya})
	e.order(t, seeded{code: "#5", date: "2026-12-31"})
	lateOne := at("2026-12-30", "10:30")
	e.order(t, seeded{code: "#6", date: "2026-12-30", due: ptr("10:00"), driver: &priya, deliveredAt: &lateOne, deliveredLate: true})
	early := at("2026-12-31", "08:30")
	e.order(t, seeded{code: "#7", date: "2026-12-30", due: ptr("23:00"), driver: &priya, deliveredAt: &early, deliveredLate: true})

	codes := func(path string) string {
		items, _ := list(t, e, path, manager)
		var out []string
		for _, it := range items {
			out = append(out, it["code"].(string))
		}
		return strings.Join(out, " ")
	}
	if got := codes("/v1/orders?late=overdue&sort=code"); got != "#1 #3 #6 #7" {
		t.Errorf("late: %s", got)
	}
	if got := codes("/v1/orders?late=ok&sort=code"); got != "#2 #4 #5" {
		t.Errorf("on time: %s", got)
	}
	if got := codes("/v1/orders?status=delivered&deliveredOn=2026-12-31"); got != "#7" {
		t.Errorf("delivered today, dated yesterday: %s", got)
	}
	if got := codes("/v1/orders?deliveredOn=2026-12-30"); got != "#6" {
		t.Errorf("delivered yesterday: %s", got)
	}

	items, _ := list(t, e, "/v1/orders?sort=code&limit=100", manager)
	byCode := map[string]map[string]any{}
	for _, it := range items {
		byCode[it["code"].(string)] = it
	}
	if byCode["#1"]["late"] != "overdue" || byCode["#1"]["minutesPast"] != float64(60) {
		t.Errorf("08:00 at 09:00: %v", byCode["#1"])
	}
	if byCode["#3"]["late"] != "overdue" || byCode["#3"]["minutesPast"] != nil {
		t.Errorf("yesterday's open order has a flag and no figure: %v", byCode["#3"])
	}
	if byCode["#6"]["late"] != "overdue" || byCode["#6"]["minutesPast"] != nil || byCode["#6"]["status"] != "delivered" {
		t.Errorf("delivered late: %v", byCode["#6"])
	}
	if byCode["#2"]["late"] != "ok" || byCode["#2"]["minutesPast"] != nil || byCode["#5"]["late"] != "ok" {
		t.Errorf("on time: %v %v", byCode["#2"], byCode["#5"])
	}
}

func TestEvaluateAndDeliveredLateFollowTheRule(t *testing.T) {
	r := Rules{GraceMinutes: 10, CutoffMin: 18 * 60}
	cases := []struct {
		name, date string
		due        *int
		now        int
		late       bool
		past       *int
	}{
		{"before its time", "2026-12-31", ptr(600), 590, false, nil},
		{"at the limit", "2026-12-31", ptr(600), 610, false, nil},
		{"a minute over", "2026-12-31", ptr(600), 611, true, ptr(11)},
		{"25 minutes past", "2026-12-31", ptr(600), 625, true, ptr(25)},
		{"no time, before cut-off", "2026-12-31", nil, 1080, false, nil},
		{"no time, past cut-off", "2026-12-31", nil, 1105, true, ptr(25)},
		{"earlier day", "2026-12-30", nil, 0, true, nil},
		{"later day", "2027-01-01", ptr(0), 1439, false, nil},
		{"due 23:50 does not wrap", "2026-12-31", ptr(23*60 + 50), 1439, false, nil},
	}
	for _, c := range cases {
		late, past := Evaluate(c.date, c.due, "2026-12-31", c.now, r)
		if late != c.late || (past == nil) != (c.past == nil) || (past != nil && *past != *c.past) {
			t.Errorf("%s: %v %v, want %v %v", c.name, late, past, c.late, c.past)
		}
	}
	d := func(day, hhmm string) time.Time { return at(day, hhmm) }
	if !DeliveredLate("2026-12-31", ptr(600), d("2026-12-31", "10:30"), r) {
		t.Error("10:30 against 10:00 + 10")
	}
	if DeliveredLate("2026-12-31", ptr(600), d("2026-12-31", "10:05"), r) {
		t.Error("10:05 against 10:00 + 10")
	}
	if !DeliveredLate("2026-12-30", ptr(600), d("2026-12-31", "08:00"), r) {
		t.Error("dated before the day it was delivered")
	}
	if DeliveredLate("2027-01-01", nil, d("2026-12-31", "23:59"), r) {
		t.Error("dated after the day it was delivered")
	}
}

func TestTheSQLRuleAgreesWithTheGoRule(t *testing.T) {
	e := setup(t)
	r := Rules{GraceMinutes: 10, CutoffMin: 18 * 60}
	for _, date := range []string{"2026-12-30", "2026-12-31", "2027-01-01"} {
		for _, due := range []*int{nil, ptr(0), ptr(600), ptr(23*60 + 50)} {
			for _, now := range []int{0, 599, 600, 610, 611, 1080, 1081, 1439} {
				late, _ := Evaluate(date, due, "2026-12-31", now, r)
				var dueText *string
				if due != nil {
					dueText = ptr(fmt.Sprintf("%02d:%02d", *due/60, *due%60))
				}
				var sql bool
				err := e.pool.QueryRow(context.Background(),
					`SELECT is_open_late($1::text::date, $2::text::time, '2026-12-31'::date, $3::int, $4::int, $5::int)`,
					date, dueText, now, r.GraceMinutes, r.CutoffMin).Scan(&sql)
				if err != nil {
					t.Fatal(err)
				}
				if sql != late {
					t.Errorf("%s due %v now %d: SQL %v, Go %v", date, due, now, sql, late)
				}
			}
		}
	}
}

func TestTheExportIsOneReadableFileForBothButtons(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	sam := e.account(t, "Sam Whitfield", "driver")
	for i := 1; i <= 25; i++ {
		o := seeded{code: fmt.Sprintf("#%d", 1100+i), date: "2026-12-31"}
		if i <= 7 {
			o.driver = &sam
		}
		e.order(t, o)
	}
	e.order(t, seeded{code: "#1201", customer: "=SUM(A1)", address: `12 Mill Lane, "Rear" door`, date: "2026-12-31",
		due: ptr("08:00"), driver: &sam})
	e.order(t, seeded{code: "#1202", customer: "-1 Cafe", address: "Line one", date: "2026-12-31"})

	rec := e.do("GET", "/v1/orders/export", "", manager)
	want(t, rec, 200)
	h := rec.Header()
	if h.Get("Content-Type") != "text/csv; charset=utf-8" || h.Get("X-Row-Count") != "27" || h.Get("Cache-Control") != "no-store" ||
		h.Get("Content-Disposition") != `attachment; filename="orders-2026-12-31.csv"` {
		t.Errorf("headers %v", h)
	}
	if !strings.HasPrefix(rec.Body.String(), "\uFEFF") {
		t.Error("the file does not start with the byte-order mark")
	}
	table, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(rec.Body.String(), "\uFEFF"))).ReadAll()
	if err != nil || len(table) != 28 {
		t.Fatalf("%d lines, %v", len(table), err)
	}
	if got := strings.Join(table[0], ","); got != "Order,Date,Deliver by,Customer,Address,What is in it,Driver,Status,Late,Note" {
		t.Errorf("header %s", got)
	}

	one := e.do("GET", "/v1/orders/export?code=%231201", "", manager)
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(one.Body.String(), "\uFEFF"))).ReadAll()
	if err != nil || len(rows) != 2 {
		t.Fatalf("%v %v", rows, err)
	}
	row := rows[1]
	if row[3] != "'=SUM(A1)" || row[4] != `12 Mill Lane, "Rear" door` || row[6] != "Sam Whitfield" || row[7] != "Assigned" || row[8] != "Yes" || row[2] != "08:00" {
		t.Errorf("row %q", row)
	}
	if !strings.Contains(one.Body.String(), `"12 Mill Lane, ""Rear"" door"`) || !strings.HasSuffix(one.Body.String(), "\r\n") {
		t.Errorf("quoting: %q", one.Body.String())
	}
	none := e.do("GET", "/v1/orders/export?code=%231202", "", manager)
	rows, _ = csv.NewReader(strings.NewReader(strings.TrimPrefix(none.Body.String(), "\uFEFF"))).ReadAll()
	if rows[1][3] != "'-1 Cafe" || rows[1][6] != "" || rows[1][7] != "No driver" || rows[1][8] != "No" {
		t.Errorf("no driver: %q", rows[1])
	}
	if strings.Contains(rec.Body.String(), sam) || strings.Contains(rec.Body.String(), "waiting") {
		t.Error("the file holds an id or a raw status")
	}

	if got := e.do("GET", "/v1/orders/export?driverId="+sam, "", manager).Header().Get("X-Row-Count"); got != "8" {
		t.Errorf("one driver: %s", got)
	}
	paged := e.do("GET", "/v1/orders/export?page=1&limit=20&sort=code", "", manager)
	if paged.Header().Get("X-Row-Count") != "20" || strings.Count(paged.Body.String(), "\r\n") != 21 {
		t.Errorf("a page of 20: %s %d", paged.Header().Get("X-Row-Count"), strings.Count(paged.Body.String(), "\r\n"))
	}
	if last := e.do("GET", "/v1/orders/export?page=2&limit=20", "", manager); last.Header().Get("X-Row-Count") != "7" {
		t.Errorf("last page: %s", last.Header().Get("X-Row-Count"))
	}
	if beyond := e.do("GET", "/v1/orders/export?page=9&limit=20", "", manager); beyond.Header().Get("X-Row-Count") != "0" {
		t.Errorf("past the end: %s", beyond.Header().Get("X-Row-Count"))
	}
	field, _ := refusal(t, e.do("GET", "/v1/orders/export?page=2", "", manager), 422, "VALIDATION_FAILED")
	if field != "limit" {
		t.Errorf("names %q", field)
	}
	refusal(t, e.do("GET", "/v1/orders/export?colour=red", "", manager), 400, "MALFORMED_REQUEST")
	driver := e.login(t, sam)
	refusal(t, e.do("GET", "/v1/orders/export", "", driver), 403, "PERMISSION_DENIED")
	refusal(t, e.do("GET", "/v1/orders/export", "", nil), 401, "UNAUTHENTICATED")
}

func TestAddingAnOrderGivesTheNextCodeAndTheRightStatus(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	priya := e.account(t, "Priya Nair", "driver")

	first := e.do("POST", "/v1/orders", `{"customer":"Harbour Cafe","address":"3 Quay Street","date":"2026-12-31"}`, manager)
	want(t, first, 201)
	o := object(t, first)
	if o["code"] != "#1001" || o["status"] != "waiting" || o["driverId"] != nil || o["dueBy"] != nil || o["late"] != "ok" ||
		first.Header().Get("Location") != "/v1/orders/"+o["id"].(string) ||
		first.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Errorf("first order: %s %v", first.Body.String(), first.Header())
	}

	e.order(t, seeded{code: "#1210", date: "2026-12-31"})
	e.order(t, seeded{code: "#99999999999", date: "2026-12-31"}) // a hand-written code too long to count
	e.order(t, seeded{code: "ZZ", date: "2026-12-31"})
	body := `{"customer":" Harbour Cafe ","address":"3 Quay Street","date":"2026-12-31","dueBy":"14:30","driverId":"` + strings.ToUpper(priya) +
		`","items":"2 boxes","notes":"Ring twice","code":"#5","status":"delivered","late":"overdue","id":"x"}`
	second := e.do("POST", "/v1/orders", body, manager)
	want(t, second, 201)
	o = object(t, second)
	if o["code"] != "#1211" || o["status"] != "assigned" || o["driverName"] != "Priya Nair" || o["driverId"] != priya ||
		o["dueBy"] != "14:30" || o["customer"] != "Harbour Cafe" || o["items"] != "2 boxes" || o["notes"] != "Ring twice" {
		t.Errorf("second order: %s", second.Body.String())
	}

	preview := e.do("GET", "/v1/orders/next-code", "", manager)
	want(t, preview, 200)
	if object(t, preview)["code"] != "#1212" {
		t.Errorf("preview: %s", preview.Body.String())
	}
	if e.do("GET", "/v1/orders/next-code?x=1", "", manager).Code != 400 || e.do("GET", "/v1/orders/dates?x=1", "", manager).Code != 400 {
		t.Error("a parameter on a no-parameter route")
	}
	dates := e.do("GET", "/v1/orders/dates", "", manager)
	if got := object(t, dates)["items"].([]any); len(got) != 1 || got[0] != "2026-12-31" {
		t.Errorf("dates: %s", dates.Body.String())
	}
}

func TestAddingAnOrderRefusesWhatIsWrongAndNamesTheField(t *testing.T) {
	e := setup(t)
	managerID := e.account(t, "Mira Okafor", "manager")
	manager := e.login(t, managerID)
	priya := e.account(t, "Priya Nair", "driver")
	valid := func(extra string) string {
		return `{"customer":"Harbour Cafe","address":"3 Quay Street","date":"2026-12-31"` + extra + `}`
	}
	long := func(n int) string { return strings.Repeat("a", n) }

	cases := []struct {
		name, body, field, code string
	}{
		{"customer of 61", `{"customer":"` + long(61) + `","address":"x","date":"2026-12-31"}`, "customer", "TOO_LONG"},
		{"address of 121", `{"customer":"x","address":"` + long(121) + `","date":"2026-12-31"}`, "address", "TOO_LONG"},
		{"items of 81", valid(`,"items":"` + long(81) + `"`), "items", "TOO_LONG"},
		{"notes of 201", valid(`,"notes":"` + long(201) + `"`), "notes", "TOO_LONG"},
		{"deliver by 25:99", valid(`,"dueBy":"25:99"`), "dueBy", "INVALID_FORMAT"},
		{"not a date", `{"customer":"x","address":"x","date":"2026-02-30"}`, "date", "INVALID_FORMAT"},
		{"nothing", `{}`, "customer", "REQUIRED"},
		{"blank customer", `{"customer":"   ","address":"x","date":"2026-12-31"}`, "customer", "REQUIRED"},
		{"null address", `{"customer":"x","address":null,"date":"2026-12-31"}`, "address", "REQUIRED"},
		{"customer a number", `{"customer":5,"address":"x","date":"2026-12-31"}`, "customer", "INVALID_TYPE"},
		{"null notes", valid(`,"notes":null`), "notes", "INVALID_TYPE"},
		{"unknown driver", valid(`,"driverId":"00000000-0000-4000-8000-000000000000"`), "driverId", "NOT_A_DRIVER"},
		{"the manager as driver", valid(`,"driverId":"` + managerID + `"`), "driverId", "NOT_A_DRIVER"},
		{"driver that is no id", valid(`,"driverId":"priya"`), "driverId", "NOT_A_DRIVER"},
		{"a key of its own", valid(`,"colour":"red"`), "colour", "UNKNOWN_FIELD"},
		{"a NUL", valid(`,"items":"a\u0000b"`), "items", "INVALID_FORMAT"},
	}
	for _, c := range cases {
		field, code := refusal(t, e.do("POST", "/v1/orders", c.body, manager), 422, "VALIDATION_FAILED")
		if field != c.field || code != c.code {
			t.Errorf("%s: %s %s, want %s %s", c.name, field, code, c.field, c.code)
		}
	}
	if n := e.count(t); n != 0 {
		t.Fatalf("%d orders were made by refused requests", n)
	}

	both := object(t, e.do("POST", "/v1/orders", `{"customer":"","address":"","date":"2026-12-31"}`, manager))["error"].(map[string]any)["details"].([]any)
	if len(both) != 2 || both[0].(map[string]any)["field"] != "customer" || both[1].(map[string]any)["field"] != "address" {
		t.Errorf("every wrong field, in order: %v", both)
	}

	edge := `{"customer":"` + long(60) + `","address":"` + long(120) + `","date":"2026-12-31","items":"` + long(80) + `","notes":"` + long(200) + `"}`
	want(t, e.do("POST", "/v1/orders", edge, manager), 201)
	want(t, e.do("POST", "/v1/orders", valid(`,"driverId":"`+priya+`","dueBy":""`), manager), 201)

	for _, body := range []string{`{"customer":`, `[]`, `null`, ``} {
		refusal(t, e.do("POST", "/v1/orders", body, manager), 400, "MALFORMED_REQUEST")
	}
	req := httptest.NewRequest("POST", "/v1/orders", strings.NewReader(valid("")))
	req.Header.Set("Content-Type", "text/plain")
	req.AddCookie(manager)
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	refusal(t, rec, 400, "MALFORMED_REQUEST")

	before := e.count(t)
	refusal(t, e.do("POST", "/v1/orders", valid(""), e.login(t, priya)), 403, "PERMISSION_DENIED")
	refusal(t, e.do("POST", "/v1/orders", valid(""), nil), 401, "UNAUTHENTICATED")
	if e.count(t) != before {
		t.Error("a refused caller added an order")
	}
}

func TestTwoOrdersAddedAtOnceNeverShareACode(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	e.order(t, seeded{code: "#1210", date: "2026-12-31"})
	renamed := e.order(t, seeded{code: "#1300", date: "2026-12-31"})

	const adds = 8
	var wg sync.WaitGroup
	statuses := make(chan int, adds+1)
	for i := 0; i < adds; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			statuses <- e.do("POST", "/v1/orders", `{"customer":"Racer","address":"x","date":"2026-12-31"}`, manager).Code
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		statuses <- e.do("PUT", "/v1/orders/"+renamed, `{"code":"#1215"}`, manager).Code
	}()
	wg.Wait()
	close(statuses)
	for s := range statuses {
		if s != 201 && s != 200 && s != 422 {
			t.Errorf("a concurrent write answered %d", s)
		}
	}
	var codes, distinct int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(code), count(DISTINCT code) FROM orders`).Scan(&codes, &distinct); err != nil {
		t.Fatal(err)
	}
	if codes != distinct || codes != 2+adds {
		t.Errorf("%d orders with %d distinct codes", codes, distinct)
	}
}

func TestEditingChangesTheFieldsAndTheServerAloneDecidesStatus(t *testing.T) {
	e := setup(t)
	managerID := e.account(t, "Mira Okafor", "manager")
	manager := e.login(t, managerID)
	priya, sam := e.account(t, "Priya Nair", "driver"), e.account(t, "Sam Whitfield", "driver")
	id := e.order(t, seeded{code: "#1205", customer: "Harbour Cafe", address: "3 Quay Street", date: "2026-12-31", due: ptr("14:00"), driver: &priya})
	other := e.order(t, seeded{code: "#1206", date: "2026-12-31"})
	put := func(id, body string) *httptest.ResponseRecorder { return e.do("PUT", "/v1/orders/"+id, body, manager) }

	rec := put(id, `{"address":"9 Mill Road","dueBy":"15:30"}`)
	want(t, rec, 200)
	o := object(t, rec)
	if o["address"] != "9 Mill Road" || o["dueBy"] != "15:30" || o["driverName"] != "Priya Nair" || o["customer"] != "Harbour Cafe" {
		t.Errorf("edited: %s", rec.Body.String())
	}
	got := e.do("GET", "/v1/orders/"+id, "", manager)
	if object(t, got)["address"] != "9 Mill Road" || object(t, got)["updated_at"] != o["updated_at"] {
		t.Errorf("read back: %s", got.Body.String())
	}

	again := put(id, `{"address":"9 Mill Road","customer":"Harbour Cafe","status":"assigned","driverName":"Priya Nair"}`)
	want(t, again, 200)
	if object(t, again)["updated_at"] != o["updated_at"] {
		t.Error("a save that changes nothing moved updated_at")
	}

	if rec := put(id, `{"status":"delivered","late":"ok","minutesPast":3}`); object(t, rec)["status"] != "assigned" {
		t.Errorf("status was taken from the client: %s", rec.Body.String())
	}
	var delivered bool
	if err := e.pool.QueryRow(context.Background(), `SELECT delivered_at IS NOT NULL FROM orders WHERE id = $1`, id).Scan(&delivered); err != nil || delivered {
		t.Errorf("delivered through an edit: %v %v", delivered, err)
	}

	field, code := refusal(t, put(id, `{"code":"#1206"}`), 422, "VALIDATION_FAILED")
	if field != "code" || code != "ALREADY_USED" {
		t.Errorf("code held by another: %s %s", field, code)
	}
	for body, field := range map[string]string{
		`{"address":"` + strings.Repeat("a", 121) + `"}`: "address", `{"items":"` + strings.Repeat("a", 81) + `"}`: "items",
		`{"notes":"` + strings.Repeat("a", 201) + `"}`: "notes", `{"code":"` + strings.Repeat("1", 13) + `"}`: "code",
		`{"customer":""}`: "customer", `{"colour":"red"}`: "colour", `{"code":null}`: "code",
	} {
		if f, _ := refusal(t, put(id, body), 422, "VALIDATION_FAILED"); f != field {
			t.Errorf("%s names %q, want %q", body, f, field)
		}
	}
	want(t, put(id, `{"code":"`+strings.Repeat("1", 12)+`","address":"`+strings.Repeat("a", 120)+`"}`), 200)

	// A refused edit leaves every column as it was.
	var address string
	if err := e.pool.QueryRow(context.Background(), `SELECT address FROM orders WHERE id = $1`, other).Scan(&address); err != nil || address != "1 Test Road" {
		t.Errorf("address %q %v", address, err)
	}

	// Assigning and taking back.
	if o := object(t, put(other, `{"driverId":"`+sam+`"}`)); o["status"] != "assigned" || o["driverName"] != "Sam Whitfield" {
		t.Errorf("assigned: %v", o)
	}
	if o := object(t, put(other, `{"driverId":null}`)); o["status"] != "waiting" || o["driverId"] != nil || o["driverName"] != nil {
		t.Errorf("taken back: %v", o)
	}
	put(other, `{"driverId":"`+sam+`"}`)
	if o := object(t, put(other, `{"driverId":""}`)); o["status"] != "waiting" {
		t.Errorf("cleared with an empty string: %v", o)
	}
	for _, driver := range []string{"00000000-0000-4000-8000-000000000000", managerID, "not-an-id"} {
		if f, c := refusal(t, put(other, `{"driverId":"`+driver+`"}`), 422, "VALIDATION_FAILED"); f != "driverId" || c != "NOT_A_DRIVER" {
			t.Errorf("driver %s: %s %s", driver, f, c)
		}
	}

	refusal(t, put("00000000-0000-4000-8000-000000000000", `{"customer":""}`), 404, "NOT_FOUND")
	refusal(t, put("not-a-uuid", `{}`), 404, "NOT_FOUND")
	refusal(t, put(other, `{"customer":`), 400, "MALFORMED_REQUEST")
	refusal(t, e.do("PUT", "/v1/orders/"+other, `{"address":"Anywhere"}`, e.login(t, priya)), 403, "PERMISSION_DENIED")
	refusal(t, e.do("PUT", "/v1/orders/"+other, `{"address":"Anywhere"}`, nil), 401, "UNAUTHENTICATED")
}

func TestADeliveredOrdersDriverIsLockedUntilTheDeliveryIsUndone(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	priya, sam := e.account(t, "Priya Nair", "driver"), e.account(t, "Sam Whitfield", "driver")
	when := at("2026-12-31", "08:30")
	id := e.order(t, seeded{code: "#1208", date: "2026-12-31", due: ptr("09:00"), driver: &priya, deliveredAt: &when, deliveredLate: true})
	put := func(body string) *httptest.ResponseRecorder { return e.do("PUT", "/v1/orders/"+id, body, manager) }

	for _, body := range []string{`{"driverId":"` + sam + `"}`, `{"driverId":null}`, `{"driverId":""}`} {
		rec := put(body)
		field, code := refusal(t, rec, 409, "CONFLICT")
		msg := object(t, rec)["error"].(map[string]any)["message"]
		if field != "driverId" || code != "DELIVERED_LOCKED" || msg != "A delivered order cannot be reassigned. Undo the delivery first." {
			t.Errorf("%s: %s %s %v", body, field, code, msg)
		}
	}
	var driver, status string
	if err := e.pool.QueryRow(context.Background(), `SELECT driver_id::text, status FROM orders WHERE id = $1`, id).Scan(&driver, &status); err != nil || driver != priya || status != "delivered" {
		t.Errorf("a refused change moved the order: %s %s %v", driver, status, err)
	}

	rec := put(`{"driverId":"` + priya + `","address":"New Street","dueBy":"17:00","code":"#1209"}`)
	want(t, rec, 200)
	if o := object(t, rec); o["status"] != "delivered" || o["address"] != "New Street" || o["code"] != "#1209" || o["late"] != "overdue" {
		t.Errorf("edit of a delivered order: %s", rec.Body.String())
	}

	if _, err := e.pool.Exec(context.Background(), `UPDATE orders SET status = 'assigned', delivered_at = NULL, delivered_late = false WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	rec = put(`{"driverId":"` + sam + `"}`)
	want(t, rec, 200)
	if o := object(t, rec); o["status"] != "assigned" || o["driverName"] != "Sam Whitfield" {
		t.Errorf("after the undo: %s", rec.Body.String())
	}
}

func TestOneOrderIsReadByTheManagerAndByItsOwnDriverOnly(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	priya, sam := e.account(t, "Priya Nair", "driver"), e.account(t, "Sam Whitfield", "driver")
	mine := e.order(t, seeded{code: "#1", date: "2026-12-31", driver: &priya})
	theirs := e.order(t, seeded{code: "#2", date: "2026-12-31", driver: &sam})
	free := e.order(t, seeded{code: "#3", date: "2026-12-31"})
	driver := e.login(t, priya)

	for _, id := range []string{mine, theirs, free} {
		want(t, e.do("GET", "/v1/orders/"+id, "", manager), 200)
	}
	want(t, e.do("GET", "/v1/orders/"+mine, "", driver), 200)
	for _, id := range []string{theirs, free, "00000000-0000-4000-8000-000000000000", "not-a-uuid"} {
		refusal(t, e.do("GET", "/v1/orders/"+id, "", driver), 404, "NOT_FOUND")
	}
	for _, id := range []string{"00000000-0000-4000-8000-000000000000", "not-a-uuid"} {
		refusal(t, e.do("GET", "/v1/orders/"+id, "", manager), 404, "NOT_FOUND")
	}
	refusal(t, e.do("GET", "/v1/orders/"+mine+"?x=1", "", manager), 400, "MALFORMED_REQUEST")
	refusal(t, e.do("GET", "/v1/orders/"+mine, "", nil), 401, "UNAUTHENTICATED")
}

func TestADatabaseThatRefusesAnswers503(t *testing.T) {
	e := setup(t)
	manager := e.login(t, e.account(t, "Mira Okafor", "manager"))
	e.pool.Close()
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/v1/orders", ""}, {"GET", "/v1/orders/export", ""}, {"POST", "/v1/orders", `{"customer":"a","address":"b","date":"2026-12-31"}`},
	} {
		refusal(t, e.do(c.method, c.path, c.body, manager), 503, "UNAVAILABLE")
	}
}

func TestACsvValueCannotRunAsAFormula(t *testing.T) {
	for in, out := range map[string]string{
		"=SUM(A1)": "'=SUM(A1)", "+1": "'+1", "-1": "'-1", "@x": "'@x", "\tx": "'\tx",
		"plain": "plain", "a,b": `"a,b"`, `say "hi"`: `"say ""hi"""`, "": "", "2026-12-31": "2026-12-31",
	} {
		if got := csvField(in); got != out {
			t.Errorf("%q became %q, want %q", in, got, out)
		}
	}
}
