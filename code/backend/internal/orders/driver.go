package orders

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/auth"
	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

// Driver serves the driver's stops and the two writes a driver can make on an
// order, delivering and undoing a delivery, plus the read of one order.
type Driver struct {
	pool  *pgxpool.Pool
	clock Clock
}

// NewDriver makes the handlers over pool; clock is bizclock.Now when nil.
func NewDriver(pool *pgxpool.Pool, clock Clock) *Driver {
	if clock == nil {
		clock = bizclock.Now
	}
	return &Driver{pool: pool, clock: clock}
}

// Mount registers the routes. Paths start at /v1: the edge strips /api.
func (d *Driver) Mount(mux *http.ServeMux) {
	driver := auth.RequireRole(auth.RoleDriver)
	anyone := auth.RequireRole()
	mux.Handle("GET /v1/me/stops", driver(http.HandlerFunc(d.stops)))
	mux.Handle("GET /v1/orders/{id}", anyone(http.HandlerFunc(d.get)))
	mux.Handle("POST /v1/orders/{id}/deliver", anyone(http.HandlerFunc(d.deliver)))
	mux.Handle("POST /v1/orders/{id}/undo-delivery", anyone(http.HandlerFunc(d.undo)))
}

var uuidForm = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// fail answers err through apikit and logs the ones that are the service's own.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	e := apikit.Classify(err)
	if errors.Is(err, pgx.ErrNoRows) {
		e = apikit.NotFound()
	}
	if e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path,
			"request_id", w.Header().Get(apikit.RequestIDHeader), "error", err)
	}
	apikit.Write(w, r, e)
}

func denied() *apikit.Error {
	return apikit.E(http.StatusForbidden, apikit.CodeDenied, "You do not have access to this.")
}

func unknownParameter(name string) *apikit.Error {
	return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request carries a parameter this API does not take.",
		apikit.Detail{Field: name, Code: "UNKNOWN_PARAMETER"})
}

// onlyParameters refuses any query parameter that is not allowed.
func onlyParameters(r *http.Request, allowed ...string) *apikit.Error {
next:
	for name := range r.URL.Query() {
		for _, a := range allowed {
			if name == a {
				continue next
			}
		}
		return unknownParameter(name)
	}
	return nil
}

// noBody refuses a body: deliver and undo take none, and their Content-Type is not checked.
func noBody(r *http.Request) *apikit.Error {
	n, err := io.CopyN(io.Discard, r.Body, 1)
	if n > 0 || (err != nil && !errors.Is(err, io.EOF)) {
		return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "This request takes no body.")
	}
	return nil
}

// Figures are the counts of the driver's day, derived from the two lists.
type Figures struct {
	Total     int `json:"total"`
	Left      int `json:"left"`
	Delivered int `json:"delivered"`
	Late      int `json:"late"`
}

// Stops is the answer of GET /v1/me/stops.
type Stops struct {
	Today     string  `json:"today"`
	Figures   Figures `json:"figures"`
	Open      []Order `json:"open"`
	Delivered []Order `json:"delivered"`
}

// stops lists the signed-in driver's orders. The driver is the session's; a
// driverId in the query is tolerated and read by nothing.
func (d *Driver) stops(w http.ResponseWriter, r *http.Request) {
	if e := onlyParameters(r, "driverId"); e != nil {
		apikit.Write(w, r, e)
		return
	}
	p, _ := auth.From(r.Context())
	ctx := r.Context()
	m, err := NewMoment(ctx, d.pool, d.clock)
	if err != nil {
		fail(w, r, err)
		return
	}
	dayStart, err := bizclock.At(m.Today, "00:00")
	if err != nil {
		fail(w, r, err)
		return
	}
	rows, err := d.pool.Query(ctx, `SELECT `+Columns+`, o.delivered_at FROM `+From+`
		WHERE o.driver_id = $1::uuid AND (
			(o.status <> 'delivered' AND o.date <= $2::date)
			OR (o.status = 'delivered' AND (o.date = $2::date
				OR (o.delivered_at >= $3 AND o.delivered_at < $4))))`,
		p.ID, m.Today, dayStart, dayStart.AddDate(0, 0, 1))
	if err != nil {
		fail(w, r, err)
		return
	}
	defer rows.Close()
	type stop struct {
		row         Row
		deliveredAt *time.Time
	}
	var open, done []stop
	for rows.Next() {
		var s stop
		if err := rows.Scan(append(s.row.Dest(), &s.deliveredAt)...); err != nil {
			fail(w, r, err)
			return
		}
		if s.row.Status == "delivered" {
			done = append(done, s)
		} else {
			open = append(open, s)
		}
	}
	if err := rows.Err(); err != nil {
		fail(w, r, err)
		return
	}
	sort.Slice(open, func(i, j int) bool {
		a, b := open[i].row, open[j].row
		if a.Date != b.Date {
			return a.Date < b.Date
		}
		if la, lb := m.Limit(a), m.Limit(b); la != lb {
			return la < lb
		}
		return a.Code < b.Code
	})
	sort.Slice(done, func(i, j int) bool {
		a, b := done[i], done[j]
		if a.deliveredAt != nil && b.deliveredAt != nil && !a.deliveredAt.Equal(*b.deliveredAt) {
			return a.deliveredAt.After(*b.deliveredAt)
		}
		return a.row.Code < b.row.Code
	})

	out := Stops{Today: m.Today, Open: make([]Order, 0, len(open)), Delivered: make([]Order, 0, len(done))}
	for _, s := range open {
		o := m.View(s.row)
		if o.Late == "overdue" {
			out.Figures.Late++
		}
		out.Open = append(out.Open, o)
	}
	for _, s := range done {
		out.Delivered = append(out.Delivered, m.View(s.row))
	}
	out.Figures.Left = len(out.Open)
	out.Figures.Delivered = len(out.Delivered)
	out.Figures.Total = out.Figures.Left + out.Figures.Delivered
	w.Header().Set("Cache-Control", "no-store")
	apikit.JSON(w, http.StatusOK, out)
}

// get is one order: a manager's any, a driver's only their own (404 otherwise,
// so another driver's order cannot be told from one that does not exist).
func (d *Driver) get(w http.ResponseWriter, r *http.Request) {
	if e := onlyParameters(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	id := r.PathValue("id")
	if !uuidForm.MatchString(id) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	p, _ := auth.From(r.Context())
	ctx := r.Context()
	var row Row
	err := d.pool.QueryRow(ctx, `SELECT `+Columns+` FROM `+From+` WHERE o.id = $1::uuid`, id).Scan(row.Dest()...)
	if err != nil {
		fail(w, r, err)
		return
	}
	if p.Role == auth.RoleDriver && (row.DriverID == nil || *row.DriverID != p.ID) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	m, err := NewMoment(ctx, d.pool, d.clock)
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	apikit.JSON(w, http.StatusOK, m.View(row))
}

func (d *Driver) deliver(w http.ResponseWriter, r *http.Request) { d.change(w, r, true) }
func (d *Driver) undo(w http.ResponseWriter, r *http.Request)    { d.change(w, r, false) }

// change delivers or undoes one order inside a transaction that holds the
// order's row, so two presses are served one after the other and a manager's
// reassigning cannot land between the check and the write.
func (d *Driver) change(w http.ResponseWriter, r *http.Request, deliver bool) {
	id := r.PathValue("id")
	if !uuidForm.MatchString(id) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	if e := noBody(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	if e := onlyParameters(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	p, _ := auth.From(r.Context())
	order, err := d.apply(r.Context(), p, id, deliver)
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	apikit.JSON(w, http.StatusOK, order)
}

func (d *Driver) apply(ctx context.Context, p auth.Principal, id string, deliver bool) (Order, error) {
	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var row Row
	if err := tx.QueryRow(ctx, `SELECT `+Columns+` FROM `+From+` WHERE o.id = $1::uuid FOR UPDATE OF o`, id).Scan(row.Dest()...); err != nil {
		return Order{}, err
	}
	own := row.DriverID != nil && *row.DriverID == p.ID
	switch {
	case p.Role == auth.RoleDriver && !own:
		return Order{}, denied()
	case p.Role != auth.RoleDriver && deliver && row.DriverID == nil:
		return Order{}, apikit.E(http.StatusConflict, apikit.CodeConflict, "This order has no driver yet.",
			apikit.Detail{Code: "NO_DRIVER"})
	}

	delivered := row.Status == "delivered"
	switch {
	case deliver && !delivered:
		rules, err := LoadRules(ctx, tx)
		if err != nil {
			return Order{}, err
		}
		now := d.clock()
		late := DeliveredLate(row.Date, row.DueMinutes(), now, rules)
		if _, err := tx.Exec(ctx,
			`UPDATE orders SET status = 'delivered', delivered_at = $2, delivered_late = $3 WHERE id = $1::uuid`,
			id, now, late); err != nil {
			return Order{}, err
		}
	case !deliver && delivered:
		if _, err := tx.Exec(ctx,
			`UPDATE orders SET status = 'assigned', delivered_at = NULL, delivered_late = false WHERE id = $1::uuid`,
			id); err != nil {
			return Order{}, err
		}
	}

	if err := tx.QueryRow(ctx, `SELECT `+Columns+` FROM `+From+` WHERE o.id = $1::uuid`, id).Scan(row.Dest()...); err != nil {
		return Order{}, err
	}
	m, err := NewMoment(ctx, tx, d.clock)
	if err != nil {
		return Order{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Order{}, err
	}
	return m.View(row), nil
}
