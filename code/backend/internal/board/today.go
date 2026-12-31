// Package board serves the Today screen (GET /v1/board/today) and the late
// rule's own endpoints (GET/PUT /v1/settings). The late verdict itself is
// internal/orders: this package only asks it.
package board

import (
	"context"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-19560779/backend/internal/orders"
)

// Guard is the manager-only middleware: 401 without a session, 403 for a driver.
type Guard func(http.Handler) http.Handler

type server struct {
	pool  *pgxpool.Pool
	clock orders.Clock
}

// Mount registers this package's routes. clock is the business's clock; nil
// reads bizclock.Now. Paths start at /v1: the edge strips /api.
func Mount(mux *http.ServeMux, pool *pgxpool.Pool, manager Guard, clock orders.Clock) {
	if clock == nil {
		clock = bizclock.Now
	}
	s := &server{pool: pool, clock: clock}
	mux.Handle("GET /v1/board/today", manager(http.HandlerFunc(s.today)))
	mux.HandleFunc("GET /v1/settings", s.listRules)
	mux.HandleFunc("GET /v1/settings/{id}", s.getRules)
	mux.Handle("PUT /v1/settings/{id}", manager(http.HandlerFunc(s.putRules)))
	mux.Handle("POST /v1/settings", manager(http.HandlerFunc(notAllowed)))
	mux.Handle("DELETE /v1/settings/{id}", manager(http.HandlerFunc(notAllowed)))
}

// Order is the contract's shared Order shape (services §2.7).
type Order struct {
	ID          string  `json:"id"`
	Code        string  `json:"code"`
	Customer    string  `json:"customer"`
	Address     string  `json:"address"`
	DriverID    *string `json:"driverId"`
	DriverName  *string `json:"driverName"`
	DueBy       *string `json:"dueBy"`
	Date        string  `json:"date"`
	Status      string  `json:"status"`
	Late        string  `json:"late"`
	MinutesPast *int    `json:"minutesPast"`
	Items       string  `json:"items"`
	Notes       string  `json:"notes"`
	UpdatedAt   string  `json:"updated_at"`
}

// Figures are counted over exactly the orders of the view.
type Figures struct {
	Total     int `json:"total"`
	Delivered int `json:"delivered"`
	Open      int `json:"open"`
	Assigned  int `json:"assigned"`
	NoDriver  int `json:"noDriver"`
	LateNow   int `json:"lateNow"`
}

// Driver is one driver account's counts and stops.
type Driver struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Open      int      `json:"open"`
	Delivered int      `json:"delivered"`
	OrderIDs  []string `json:"orderIds"`
}

// Day is one point of a chart, by order date.
type Day struct {
	Date      string `json:"date"`
	Delivered int    `json:"delivered"`
	Late      int    `json:"late"`
}

// View is the whole Today screen.
type View struct {
	Today      string   `json:"today"`
	WeekStart  string   `json:"weekStart"`
	Orders     []Order  `json:"orders"`
	Figures    Figures  `json:"figures"`
	Drivers    []Driver `json:"drivers"`
	LineChart  []Day    `json:"lineChart"`
	WeekChart  []Day    `json:"weekChart"`
	OnTimeRate *int     `json:"onTimeRate"`
}

func (s *server) today(w http.ResponseWriter, r *http.Request) {
	if len(r.URL.Query()) > 0 {
		name := slices.Sorted(maps.Keys(r.URL.Query()))[0]
		apikit.Write(w, r, apikit.E(http.StatusBadRequest, apikit.CodeMalformed,
			"This endpoint takes no query parameters.", apikit.Detail{Field: name, Code: "UNKNOWN_PARAMETER"}))
		return
	}
	view, err := s.build(r.Context(), s.clock())
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	apikit.JSON(w, http.StatusOK, view)
}

// Build is the view at `now`, read in one snapshot so the list, the figures,
// the charts and the rate describe the same instant.
func (s *server) build(ctx context.Context, now time.Time) (View, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return View{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	view, err := read(ctx, tx, now)
	if err != nil {
		return View{}, err
	}
	return view, tx.Commit(ctx)
}

func read(ctx context.Context, tx pgx.Tx, now time.Time) (View, error) {
	now = now.In(bizclock.Zone())
	today := bizclock.Day(now)
	nowMin := orders.MinuteOf(now)
	weekStart := mondayOf(now)
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, bizclock.Zone())
	nextDay := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, bizclock.Zone())

	rules, err := orders.LoadRules(ctx, tx)
	if err != nil {
		return View{}, err
	}
	drivers, err := readDrivers(ctx, tx)
	if err != nil {
		return View{}, err
	}
	list, err := readOrders(ctx, tx, today, dayStart, nextDay, nowMin, rules)
	if err != nil {
		return View{}, err
	}
	line, err := readChart(ctx, tx, today, nowMin, rules)
	if err != nil {
		return View{}, err
	}
	rate, err := orders.OnTimeRate(ctx, tx, weekStart, today)
	if err != nil {
		return View{}, err
	}

	week := []Day{}
	for _, d := range line {
		if d.Date >= weekStart {
			week = append(week, d)
		}
	}
	figures := tally(list, drivers)
	return View{
		Today: today, WeekStart: weekStart, Orders: orderViews(list), Figures: figures.total,
		Drivers: figures.drivers, LineChart: line, WeekChart: week, OnTimeRate: rate,
	}, nil
}

// mondayOf is the Monday of the week t falls in, "YYYY-MM-DD".
func mondayOf(t time.Time) string {
	back := (int(t.Weekday()) + 6) % 7
	return time.Date(t.Year(), t.Month(), t.Day()-back, 12, 0, 0, 0, t.Location()).Format(time.DateOnly)
}

func readDrivers(ctx context.Context, tx pgx.Tx) ([]Driver, error) {
	rows, err := tx.Query(ctx, `SELECT id::text, name FROM accounts WHERE role = 'driver' ORDER BY position, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Driver{}
	for rows.Next() {
		d := Driver{OrderIDs: []string{}}
		if err := rows.Scan(&d.ID, &d.Name); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// row is an order read from the database with its verdict and sort key.
type row struct {
	Order
	limit int
}

func readOrders(ctx context.Context, tx pgx.Tx, today string, dayStart, nextDay time.Time, nowMin int, rules orders.Rules) ([]row, error) {
	rows, err := tx.Query(ctx, `
		SELECT o.id::text, o.code, o.customer, o.address, o.driver_id::text, a.name,
		       to_char(o.due_by, 'HH24:MI'), to_char(o.date, 'YYYY-MM-DD'),
		       o.status, o.delivered_late, o.items, o.notes, o.updated_at
		FROM orders o LEFT JOIN accounts a ON a.id = o.driver_id
		WHERE (o.status <> 'delivered' AND o.date <= $1::text::date)
		   OR (o.status = 'delivered' AND (o.date = $1::text::date
		        OR (o.delivered_at >= $2 AND o.delivered_at < $3)))`,
		today, dayStart, nextDay)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []row{}
	for rows.Next() {
		var o row
		var deliveredLate bool
		var updated time.Time
		if err := rows.Scan(&o.ID, &o.Code, &o.Customer, &o.Address, &o.DriverID, &o.DriverName,
			&o.DueBy, &o.Date, &o.Status, &deliveredLate, &o.Items, &o.Notes, &updated); err != nil {
			return nil, err
		}
		var dueMin *int
		if o.DueBy != nil {
			if m, ok := orders.ParseMinutes(*o.DueBy); ok {
				dueMin = &m
			}
		}
		o.limit = rules.Limit(dueMin)
		o.Late = "ok"
		if o.Status == "delivered" {
			if deliveredLate {
				o.Late = "overdue"
			}
		} else if late, past := orders.Evaluate(o.Date, dueMin, today, nowMin, rules); late {
			o.Late, o.MinutesPast = "overdue", past
		}
		o.UpdatedAt = updated.UTC().Format("2006-01-02T15:04:05-07:00")
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Date != b.Date {
			return a.Date < b.Date
		}
		if a.limit != b.limit {
			return a.limit < b.limit
		}
		return a.Code < b.Code
	})
	return out, nil
}

// readChart is the last nine order dates up to today that have orders, oldest
// first: per date the delivered orders and the late ones (open late plus
// delivered late).
func readChart(ctx context.Context, tx pgx.Tx, today string, nowMin int, rules orders.Rules) ([]Day, error) {
	rows, err := tx.Query(ctx, `
		SELECT to_char(o.date, 'YYYY-MM-DD'),
		       count(*) FILTER (WHERE o.status = 'delivered'),
		       count(*) FILTER (WHERE (o.status = 'delivered' AND o.delivered_late)
		                           OR (o.status <> 'delivered'
		                               AND is_open_late(o.date, o.due_by, $1::text::date, $2::integer, $3::integer, $4::integer)))
		FROM orders o
		WHERE o.date IN (SELECT date FROM orders WHERE date <= $1::text::date GROUP BY date ORDER BY date DESC LIMIT 9)
		GROUP BY o.date ORDER BY o.date`,
		today, nowMin, rules.GraceMinutes, rules.CutoffMin)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Day{}
	for rows.Next() {
		var d Day
		if err := rows.Scan(&d.Date, &d.Delivered, &d.Late); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

type tallied struct {
	total   Figures
	drivers []Driver
}

// tally counts the figures and the per-driver stops over the listed orders, so
// they equal the list on screen by construction. Each driver's stops are the
// open ones first, then the delivered ones, in the list's order.
func tally(list []row, drivers []Driver) tallied {
	var f Figures
	f.Total = len(list)
	byDriver := map[string]*Driver{}
	for i := range drivers {
		byDriver[drivers[i].ID] = &drivers[i]
	}
	for _, o := range list {
		if o.Status == "delivered" {
			f.Delivered++
			continue
		}
		f.Open++
		if o.DriverID != nil {
			f.Assigned++
		} else {
			f.NoDriver++
		}
		if o.Late == "overdue" {
			f.LateNow++
		}
	}
	for _, delivered := range []bool{false, true} {
		for _, o := range list {
			if o.DriverID == nil || (o.Status == "delivered") != delivered {
				continue
			}
			d, ok := byDriver[*o.DriverID]
			if !ok {
				continue
			}
			d.OrderIDs = append(d.OrderIDs, o.ID)
			if delivered {
				d.Delivered++
			} else {
				d.Open++
			}
		}
	}
	return tallied{total: f, drivers: drivers}
}

func orderViews(list []row) []Order {
	out := make([]Order, len(list))
	for i, o := range list {
		out[i] = o.Order
	}
	return out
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
