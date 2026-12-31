package orders_test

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
	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-19560779/backend/internal/dbx"
	"github.com/ThanhNV121097/project-19560779/backend/internal/orders"
	"github.com/ThanhNV121097/project-19560779/backend/migrations"
)

const today, yesterday = "2026-12-31", "2026-12-30"

type env struct {
	pool    *pgxpool.Pool
	h       http.Handler
	mu      sync.Mutex
	now     time.Time
	cookies map[string]*http.Cookie
	ids     map[string]string
}

func at(t *testing.T, day, clock string) time.Time {
	t.Helper()
	m, err := bizclock.At(day, clock)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// setup migrates a schema of its own in the test database, seeds the late rule
// (10 minutes of grace, cut-off 18:00), a manager and drivers Priya and Jonah
// with a session each, and fixes the business clock at 10:20 on 2026-12-31.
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
	if _, err := pool.Exec(ctx, `INSERT INTO settings (id, grace_minutes, day_cutoff) VALUES ('rules', 10, '18:00')`); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.New(pool); err != nil {
		t.Fatal(err)
	}
	e := &env{pool: pool, now: at(t, today, "10:20"), cookies: map[string]*http.Cookie{}, ids: map[string]string{}}
	for _, a := range []struct{ key, name, role string }{
		{"manager", "Mira Okafor", "manager"}, {"priya", "Priya Nair", "driver"}, {"jonah", "Jonah Reyes", "driver"},
	} {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO accounts (name, email, role, source) VALUES ($1, $2, $3, 'demo') RETURNING id::text`,
			a.name, a.key+"@example.com", a.role).Scan(&id); err != nil {
			t.Fatal(err)
		}
		raw := make([]byte, 32)
		_, _ = rand.Read(raw)
		sum := sha256.Sum256(raw)
		if _, err := pool.Exec(ctx,
			`INSERT INTO sessions (account_id, token_hash, expires_at) VALUES ($1::uuid, $2, now() + interval '1 day')`, id, sum[:]); err != nil {
			t.Fatal(err)
		}
		e.ids[a.key] = id
		e.cookies[a.key] = &http.Cookie{Name: auth.CookieName, Value: base64.RawURLEncoding.EncodeToString(raw)}
	}
	mux := http.NewServeMux()
	orders.NewDriver(pool, func() time.Time {
		e.mu.Lock()
		defer e.mu.Unlock()
		return e.now
	}).Mount(mux)
	e.h = apikit.RequestID(apikit.PathGuard(mux))
	return e
}

func (e *env) clock(t time.Time) {
	e.mu.Lock()
	e.now = t
	e.mu.Unlock()
}

// order inserts one order and returns its id. due and driver may be empty;
// deliveredAt non-nil makes it delivered.
func (e *env) order(t *testing.T, code, date, due, driver string, deliveredAt *time.Time, deliveredLate bool) string {
	t.Helper()
	var drv, dueBy *string
	if driver != "" {
		drv = new(string)
		*drv = e.ids[driver]
	}
	if due != "" {
		dueBy = &due
	}
	status := "waiting"
	switch {
	case deliveredAt != nil:
		status = "delivered"
	case drv != nil:
		status = "assigned"
	}
	var id string
	err := e.pool.QueryRow(context.Background(), `INSERT INTO orders (code, customer, address, driver_id, due_by, date, status, delivered_at, delivered_late, notes)
		VALUES ($1, 'Customer '||$1, 'Address '||$1, $2::uuid, $3::time, $4::date, $5, $6, $7, 'note '||$1) RETURNING id::text`,
		code, drv, dueBy, date, status, deliveredAt, deliveredLate).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (e *env) do(method, path, who, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if c := e.cookies[who]; c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func status(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status %d, want %d: %s", rec.Code, want, rec.Body.String())
	}
}

func errCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Details []struct {
				Code string `json:"code"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("not an envelope: %s", rec.Body.String())
	}
	if len(body.Error.Details) > 0 {
		return body.Error.Code + "/" + body.Error.Details[0].Code
	}
	return body.Error.Code
}

func codes(list []orders.Order) []string {
	out := make([]string, 0, len(list))
	for _, o := range list {
		out = append(out, o.Code)
	}
	return out
}

func stops(t *testing.T, rec *httptest.ResponseRecorder) orders.Stops {
	t.Helper()
	status(t, rec, http.StatusOK)
	var s orders.Stops
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func equal(a, b []string) bool { return strings.Join(a, ",") == strings.Join(b, ",") }

func TestStopsAreTheSessionDriversOwnInOrder(t *testing.T) {
	e := setup(t)
	d := func(day, clock string) *time.Time { m := at(t, day, clock); return &m }
	e.order(t, "#1", today, "11:00", "priya", nil, false)
	e.order(t, "#2", today, "09:00", "priya", nil, false)
	e.order(t, "#3", today, "", "priya", nil, false)
	e.order(t, "#4", yesterday, "17:00", "priya", nil, false)
	e.order(t, "#5", today, "08:00", "priya", d(today, "08:05"), false)
	e.order(t, "#6", yesterday, "10:00", "priya", d(yesterday, "10:05"), false)
	e.order(t, "#7", yesterday, "10:00", "priya", d(today, "07:00"), true)
	e.order(t, "#8", "2027-01-02", "10:00", "priya", nil, false)
	e.order(t, "#9", today, "09:00", "jonah", nil, false)
	e.order(t, "#10", today, "", "", nil, false)

	rec := e.do("GET", "/v1/me/stops", "priya", "")
	got := stops(t, rec)
	if want := []string{"#4", "#2", "#1", "#3"}; !equal(codes(got.Open), want) {
		t.Errorf("open = %v, want %v", codes(got.Open), want)
	}
	if want := []string{"#5", "#7"}; !equal(codes(got.Delivered), want) {
		t.Errorf("delivered = %v, want %v (newest first; the yesterday-delivered #6 is not shown)", codes(got.Delivered), want)
	}
	if got.Figures != (orders.Figures{Total: 6, Left: 4, Delivered: 2, Late: 2}) {
		t.Errorf("figures = %+v", got.Figures)
	}
	if got.Today != today {
		t.Errorf("today = %q", got.Today)
	}
	if o := got.Open[1]; o.Late != "overdue" || o.MinutesPast == nil || *o.MinutesPast != 80 {
		t.Errorf("#2 is 80 minutes past 09:00 at 10:20: %+v", o)
	}
	if o := got.Open[0]; o.Late != "overdue" || o.MinutesPast != nil {
		t.Errorf("an earlier day is late with no figure: %+v", o)
	}
	if o := got.Delivered[1]; o.Late != "overdue" || o.MinutesPast != nil || o.Status != "delivered" {
		t.Errorf("#7 was delivered late: %+v", o)
	}
	for _, other := range []string{"#9", "#10", "Jonah", "Customer #9"} {
		if strings.Contains(rec.Body.String(), other) {
			t.Errorf("the answer holds %q, which is not Priya's", other)
		}
	}
	if rec.Header().Get("Content-Type") != "application/json; charset=utf-8" || rec.Header().Get("X-Request-Id") == "" {
		t.Errorf("envelope headers: %v", rec.Header())
	}

	// A driverId in the query is read by nothing.
	withParam := e.do("GET", "/v1/me/stops?driverId="+e.ids["jonah"], "priya", "")
	if withParam.Body.String() != rec.Body.String() {
		t.Errorf("driverId changed the answer:\n%s\n%s", withParam.Body.String(), rec.Body.String())
	}
	status(t, e.do("GET", "/v1/me/stops?driverId=not-a-uuid", "priya", ""), http.StatusOK)
	bad := e.do("GET", "/v1/me/stops?page=2", "priya", "")
	status(t, bad, http.StatusBadRequest)
	if errCode(t, bad) != "MALFORMED_REQUEST/UNKNOWN_PARAMETER" {
		t.Errorf("code = %s", errCode(t, bad))
	}

	status(t, e.do("GET", "/v1/me/stops", "", ""), http.StatusUnauthorized)
	status(t, e.do("GET", "/v1/me/stops", "manager", ""), http.StatusForbidden)

	empty := stops(t, e.do("GET", "/v1/me/stops", "jonah", ""))
	if len(empty.Open) != 1 || len(empty.Delivered) != 0 {
		t.Errorf("jonah: %+v", empty)
	}
}

func TestAnEmptyDayIsAnAnswerNotAnError(t *testing.T) {
	e := setup(t)
	rec := e.do("GET", "/v1/me/stops", "priya", "")
	s := stops(t, rec)
	if s.Figures != (orders.Figures{}) {
		t.Errorf("figures = %+v", s.Figures)
	}
	if !strings.Contains(rec.Body.String(), `"open":[]`) || !strings.Contains(rec.Body.String(), `"delivered":[]`) {
		t.Errorf("empty lists must be [] not null: %s", rec.Body.String())
	}
}

func TestDeliverDecidesLateOnTheServerClock(t *testing.T) {
	e := setup(t)
	cases := []struct {
		name, date, due, clock string
		late                   bool
	}{
		{"SC-16 due 10:00, 10:30", today, "10:00", "10:30", true},
		{"SC-17 due 10:00, 10:05", today, "10:00", "10:05", false},
		{"SC-25 dated yesterday, delivered at 08:00", yesterday, "10:00", "08:00", true},
		{"no time, before the cut-off", today, "", "17:59", false},
	}
	for _, c := range cases {
		id := e.order(t, "#"+c.name[:5], c.date, c.due, "priya", nil, false)
		e.clock(at(t, today, c.clock))
		rec := e.do("POST", "/v1/orders/"+id+"/deliver", "priya", "")
		status(t, rec, http.StatusOK)
		var o orders.Order
		if err := json.Unmarshal(rec.Body.Bytes(), &o); err != nil {
			t.Fatal(err)
		}
		if o.Status != "delivered" || (o.Late == "overdue") != c.late || o.MinutesPast != nil {
			t.Errorf("%s: %+v", c.name, o)
		}
		if o.DriverName == nil || *o.DriverName != "Priya Nair" {
			t.Errorf("%s: the delivering driver is the assigned one: %+v", c.name, o.DriverName)
		}
	}
}

func TestDeliverIsIdempotentAndKeepsTheFirstTime(t *testing.T) {
	e := setup(t)
	id := e.order(t, "#7", today, "10:00", "priya", nil, false)
	e.clock(at(t, today, "10:05"))
	status(t, e.do("POST", "/v1/orders/"+id+"/deliver", "priya", ""), http.StatusOK)
	var first, firstUpdated time.Time
	read := func(into *time.Time, updated *time.Time) {
		if err := e.pool.QueryRow(context.Background(), `SELECT delivered_at, updated_at FROM orders WHERE id = $1::uuid`, id).Scan(into, updated); err != nil {
			t.Fatal(err)
		}
	}
	read(&first, &firstUpdated)

	e.clock(at(t, today, "11:45"))
	status(t, e.do("POST", "/v1/orders/"+id+"/deliver", "priya", ""), http.StatusOK)
	var second, secondUpdated time.Time
	read(&second, &secondUpdated)
	if !first.Equal(second) || !firstUpdated.Equal(secondUpdated) {
		t.Errorf("a second press rewrote the delivery: %v → %v, %v → %v", first, second, firstUpdated, secondUpdated)
	}
	if !first.Equal(at(t, today, "10:05")) {
		t.Errorf("delivered_at = %v, want the server clock 10:05", first)
	}
}

func TestTwoPressesAtOnceDeliverOnce(t *testing.T) {
	e := setup(t)
	id := e.order(t, "#7", today, "10:00", "priya", nil, false)
	var wg sync.WaitGroup
	codesSeen := make([]int, 8)
	for i := range codesSeen {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codesSeen[i] = e.do("POST", "/v1/orders/"+id+"/deliver", "priya", "").Code
		}()
	}
	wg.Wait()
	for i, c := range codesSeen {
		if c != http.StatusOK {
			t.Errorf("press %d answered %d", i, c)
		}
	}
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM orders WHERE status = 'delivered'`).Scan(&n); err != nil || n != 1 {
		t.Errorf("delivered orders = %d, %v", n, err)
	}
}

func TestDeliverRefusals(t *testing.T) {
	e := setup(t)
	jonahs := e.order(t, "#1", today, "10:00", "jonah", nil, false)
	nobody := e.order(t, "#2", today, "10:00", "", nil, false)
	mine := e.order(t, "#3", today, "10:00", "priya", nil, false)
	state := func(id string) string {
		var s string
		if err := e.pool.QueryRow(context.Background(), `SELECT status FROM orders WHERE id = $1::uuid`, id).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}

	rec := e.do("POST", "/v1/orders/"+jonahs+"/deliver", "priya", "")
	status(t, rec, http.StatusForbidden)
	if errCode(t, rec) != "PERMISSION_DENIED" || state(jonahs) != "assigned" {
		t.Errorf("another driver's order: %s, state %s", errCode(t, rec), state(jonahs))
	}
	status(t, e.do("POST", "/v1/orders/"+nobody+"/deliver", "priya", ""), http.StatusForbidden)
	if state(nobody) != "waiting" {
		t.Errorf("an order with no driver changed to %s", state(nobody))
	}
	status(t, e.do("POST", "/v1/orders/"+mine+"/deliver", "", ""), http.StatusUnauthorized)
	status(t, e.do("POST", "/v1/orders/00000000-0000-4000-8000-000000000000/deliver", "priya", ""), http.StatusNotFound)
	status(t, e.do("POST", "/v1/orders/not-an-id/deliver", "priya", ""), http.StatusNotFound)

	bad := e.do("POST", "/v1/orders/"+mine+"/deliver", "priya", `{"status":"delivered"}`)
	status(t, bad, http.StatusBadRequest)
	if errCode(t, bad) != "MALFORMED_REQUEST" || state(mine) != "assigned" {
		t.Errorf("a body: %s, state %s", errCode(t, bad), state(mine))
	}

	conflict := e.do("POST", "/v1/orders/"+nobody+"/deliver", "manager", "")
	status(t, conflict, http.StatusConflict)
	if errCode(t, conflict) != "CONFLICT/NO_DRIVER" {
		t.Errorf("manager on an order with no driver: %s", errCode(t, conflict))
	}
}

func TestAManagersPressRecordsTheAssignedDriver(t *testing.T) {
	e := setup(t)
	id := e.order(t, "#1", today, "10:00", "priya", nil, false)
	rec := e.do("POST", "/v1/orders/"+id+"/deliver", "manager", "")
	status(t, rec, http.StatusOK)
	var driver, name string
	if err := e.pool.QueryRow(context.Background(),
		`SELECT o.driver_id::text, a.name FROM orders o JOIN accounts a ON a.id = o.driver_id WHERE o.id = $1::uuid`, id).Scan(&driver, &name); err != nil {
		t.Fatal(err)
	}
	if driver != e.ids["priya"] || name != "Priya Nair" {
		t.Errorf("delivering driver = %s (%s), want Priya", driver, name)
	}
}

func TestUndoReturnsTheStopToAssigned(t *testing.T) {
	e := setup(t)
	when := at(t, today, "10:40")
	id := e.order(t, "#1", today, "10:00", "priya", &when, true)
	other := e.order(t, "#2", today, "10:00", "jonah", &when, true)

	status(t, e.do("POST", "/v1/orders/"+other+"/undo-delivery", "priya", ""), http.StatusForbidden)
	status(t, e.do("POST", "/v1/orders/"+id+"/undo-delivery", "", ""), http.StatusUnauthorized)

	rec := e.do("POST", "/v1/orders/"+id+"/undo-delivery", "priya", "")
	status(t, rec, http.StatusOK)
	var o orders.Order
	if err := json.Unmarshal(rec.Body.Bytes(), &o); err != nil {
		t.Fatal(err)
	}
	if o.Status != "assigned" || o.Late != "overdue" || o.MinutesPast == nil || *o.MinutesPast != 20 {
		t.Errorf("undone at 10:20 for 10:00: %+v", o)
	}
	var deliveredAt *time.Time
	var late bool
	if err := e.pool.QueryRow(context.Background(), `SELECT delivered_at, delivered_late FROM orders WHERE id = $1::uuid`, id).Scan(&deliveredAt, &late); err != nil {
		t.Fatal(err)
	}
	if deliveredAt != nil || late {
		t.Errorf("delivery time %v and late mark %v are not cleared", deliveredAt, late)
	}
	// An open order is returned unchanged.
	status(t, e.do("POST", "/v1/orders/"+id+"/undo-delivery", "priya", ""), http.StatusOK)
	// A manager can undo any, and the other driver's order stays theirs.
	status(t, e.do("POST", "/v1/orders/"+other+"/undo-delivery", "manager", ""), http.StatusOK)
	var driver string
	if err := e.pool.QueryRow(context.Background(), `SELECT driver_id::text FROM orders WHERE id = $1::uuid`, other).Scan(&driver); err != nil || driver != e.ids["jonah"] {
		t.Errorf("driver after undo = %s, %v", driver, err)
	}
}

func TestOneOrderIsReadByItsOwnerOrAManager(t *testing.T) {
	e := setup(t)
	mine := e.order(t, "#1", today, "10:00", "priya", nil, false)
	jonahs := e.order(t, "#2", today, "10:00", "jonah", nil, false)
	nobody := e.order(t, "#3", today, "10:00", "", nil, false)

	status(t, e.do("GET", "/v1/orders/"+mine, "priya", ""), http.StatusOK)
	status(t, e.do("GET", "/v1/orders/"+mine, "manager", ""), http.StatusOK)
	status(t, e.do("GET", "/v1/orders/"+jonahs, "manager", ""), http.StatusOK)
	status(t, e.do("GET", "/v1/orders/"+mine, "", ""), http.StatusUnauthorized)
	var bodies []string
	for _, id := range []string{jonahs, nobody, "00000000-0000-4000-8000-000000000000", "nope"} {
		rec := e.do("GET", "/v1/orders/"+id, "priya", "")
		status(t, rec, http.StatusNotFound)
		bodies = append(bodies, errCode(t, rec))
	}
	for _, b := range bodies {
		if b != "NOT_FOUND" {
			t.Errorf("code = %s", b)
		}
	}
	status(t, e.do("GET", "/v1/orders/"+mine+"?x=1", "priya", ""), http.StatusBadRequest)
}
