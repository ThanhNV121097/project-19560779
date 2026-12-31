// Package reports serves the manager's weekly report (GET /v1/reports/weekly).
// Every figure is counted by the database over the orders of the week, keyed
// on the order's date; the late verdict is internal/orders' and the SQL twin
// is_open_late, never a second rule.
package reports

import (
	"context"
	"log/slog"
	"maps"
	"net/http"
	"slices"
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

// Mount registers this package's route. clock is the business's clock; nil
// reads bizclock.Now. Paths start at /v1: the edge strips /api.
func Mount(mux *http.ServeMux, pool *pgxpool.Pool, manager Guard, clock orders.Clock) {
	if clock == nil {
		clock = bizclock.Now
	}
	s := &server{pool: pool, clock: clock}
	mux.Handle("GET /v1/reports/weekly", manager(http.HandlerFunc(s.weekly)))
}

// Totals are the week's counts over every order dated in it.
type Totals struct {
	Orders    int `json:"orders"`
	Delivered int `json:"delivered"`
	Late      int `json:"late"`
}

// Day is one point of the chart: an order date that has orders.
type Day struct {
	Date      string `json:"date"`
	Delivered int    `json:"delivered"`
	Late      int    `json:"late"`
}

// DriverRow is one driver account's week.
type DriverRow struct {
	DriverID   string `json:"driverId"`
	Name       string `json:"name"`
	Orders     int    `json:"orders"`
	Delivered  int    `json:"delivered"`
	Late       int    `json:"late"`
	OnTimeRate *int   `json:"onTimeRate"`
}

// Loose is the week's orders that have no driver.
type Loose struct {
	Orders    int `json:"orders"`
	Delivered int `json:"delivered"`
	Late      int `json:"late"`
}

// Report is the contract's §3.24 body.
type Report struct {
	Week           string      `json:"week"`
	From           string      `json:"from"`
	To             string      `json:"to"`
	CountedThrough string      `json:"countedThrough"`
	Totals         Totals      `json:"totals"`
	OnTimeRate     *int        `json:"onTimeRate"`
	Days           []Day       `json:"days"`
	Drivers        []DriverRow `json:"drivers"`
	NoDriver       *Loose      `json:"noDriver"`
}

func (s *server) weekly(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	for _, name := range slices.Sorted(maps.Keys(q)) {
		if name != "week" {
			apikit.Write(w, r, apikit.E(http.StatusBadRequest, apikit.CodeMalformed,
				"This endpoint takes only the week parameter.", apikit.Detail{Field: name, Code: "UNKNOWN_PARAMETER"}))
			return
		}
	}
	week := "this"
	if values, ok := q["week"]; ok {
		if len(values) != 1 || (values[0] != "this" && values[0] != "last") {
			apikit.Write(w, r, apikit.Invalid(apikit.Detail{Field: "week", Code: "INVALID_VALUE", Message: "Week must be this or last."}))
			return
		}
		week = values[0]
	}
	report, err := s.build(r.Context(), week, s.clock())
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	apikit.JSON(w, http.StatusOK, report)
}

// Span is the week's Monday, Sunday and last counted day on the business
// calendar: a week stops at today while it is running.
func Span(now time.Time, week string) (from, to, through string) {
	now = now.In(bizclock.Zone())
	back := (int(now.Weekday()) + 6) % 7
	if week == "last" {
		back += 7
	}
	day := func(offset int) string {
		return time.Date(now.Year(), now.Month(), now.Day()-back+offset, 12, 0, 0, 0, bizclock.Zone()).Format(time.DateOnly)
	}
	from, to = day(0), day(6)
	through = to
	if week != "last" {
		through = bizclock.Day(now)
	}
	return from, to, through
}

// build reads the report in one snapshot so totals, days, drivers and rate
// describe the same instant.
func (s *server) build(ctx context.Context, week string, now time.Time) (Report, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return Report{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	report, err := read(ctx, tx, week, now)
	if err != nil {
		return Report{}, err
	}
	return report, tx.Commit(ctx)
}

// lateNow is the one late expression: open and late now, or delivered late.
const lateNow = `((status = 'delivered' AND delivered_late)
	OR (status <> 'delivered' AND is_open_late(date, due_by, $3::text::date, $4::integer, $5::integer, $6::integer)))`

func read(ctx context.Context, tx pgx.Tx, week string, now time.Time) (Report, error) {
	now = now.In(bizclock.Zone())
	from, to, through := Span(now, week)
	today := bizclock.Day(now)
	nowMin := orders.MinuteOf(now)
	rules, err := orders.LoadRules(ctx, tx)
	if err != nil {
		return Report{}, err
	}
	args := []any{from, through, today, nowMin, rules.GraceMinutes, rules.CutoffMin}

	out := Report{Week: week, From: from, To: to, CountedThrough: through, Days: []Day{}, Drivers: []DriverRow{}}

	days, err := tx.Query(ctx, `
		SELECT to_char(date, 'YYYY-MM-DD'),
		       count(*),
		       count(*) FILTER (WHERE status = 'delivered'),
		       count(*) FILTER (WHERE `+lateNow+`)
		FROM orders
		WHERE date BETWEEN $1::text::date AND $2::text::date
		GROUP BY date ORDER BY date`, args...)
	if err != nil {
		return Report{}, err
	}
	defer days.Close()
	for days.Next() {
		var d Day
		var n int
		if err := days.Scan(&d.Date, &n, &d.Delivered, &d.Late); err != nil {
			return Report{}, err
		}
		out.Days = append(out.Days, d)
		out.Totals.Orders += n
		out.Totals.Delivered += d.Delivered
		out.Totals.Late += d.Late
	}
	if err := days.Err(); err != nil {
		return Report{}, err
	}
	days.Close()

	// One statement for every driver (idle ones with zeros), any other account
	// that owns an order of the week, and the orders nobody has (NULL id, last).
	rows, err := tx.Query(ctx, `
		WITH w AS (
		  SELECT driver_id,
		         count(*) AS orders,
		         count(*) FILTER (WHERE status = 'delivered') AS delivered,
		         count(*) FILTER (WHERE status = 'delivered' AND NOT delivered_late) AS on_time,
		         count(*) FILTER (WHERE `+lateNow+`) AS late
		  FROM orders
		  WHERE date BETWEEN $1::text::date AND $2::text::date
		  GROUP BY driver_id)
		SELECT a.id::text, a.name,
		       coalesce(w.orders, 0), coalesce(w.delivered, 0), coalesce(w.late, 0), coalesce(w.on_time, 0)
		FROM accounts a
		FULL OUTER JOIN w ON w.driver_id = a.id
		WHERE a.role = 'driver' OR w.orders IS NOT NULL
		ORDER BY (a.id IS NULL), lower(a.name), a.id`, args...)
	if err != nil {
		return Report{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, name *string
		var n, delivered, late, onTime int
		if err := rows.Scan(&id, &name, &n, &delivered, &late, &onTime); err != nil {
			return Report{}, err
		}
		if id == nil {
			out.NoDriver = &Loose{Orders: n, Delivered: delivered, Late: late}
			continue
		}
		row := DriverRow{DriverID: *id, Orders: n, Delivered: delivered, Late: late, OnTimeRate: rate(onTime, delivered)}
		if name != nil {
			row.Name = *name
		}
		out.Drivers = append(out.Drivers, row)
	}
	if err := rows.Err(); err != nil {
		return Report{}, err
	}
	rows.Close()

	out.OnTimeRate, err = orders.OnTimeRate(ctx, tx, from, through)
	if err != nil {
		return Report{}, err
	}
	return out, nil
}

// rate is ok/n as a whole percentage, half up, in integers; nil when n is 0.
// It is the rounding orders.OnTimeRate uses.
func rate(ok, n int) *int {
	if n == 0 {
		return nil
	}
	r := (200*ok + n) / (2 * n)
	return &r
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
