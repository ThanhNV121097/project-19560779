package orders

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/auth"
	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
	"github.com/ThanhNV121097/project-19560779/backend/internal/collections"
)

const (
	listBudget   = 10 * time.Second
	exportBudget = 30 * time.Second
)

// Service is the order handlers over one database pool.
type Service struct {
	pool  *pgxpool.Pool
	clock Clock
}

// New makes the service on the business's own clock.
func New(pool *pgxpool.Pool) *Service { return &Service{pool: pool, clock: bizclock.Now} }

// Mount registers the order routes. Paths start at /v1: the edge strips /api.
// GET /v1/orders/{id} is one handler with both arms, so it is mounted here once.
func (s *Service) Mount(mux *http.ServeMux) {
	manager := auth.RequireRole(auth.RoleManager)
	anyone := auth.RequireRole()
	mux.Handle("GET /v1/orders", manager(http.HandlerFunc(s.list)))
	mux.Handle("GET /v1/orders/dates", manager(http.HandlerFunc(s.dates)))
	mux.Handle("GET /v1/orders/next-code", manager(http.HandlerFunc(s.nextCode)))
	mux.Handle("GET /v1/orders/export", manager(http.HandlerFunc(s.export)))
	mux.Handle("GET /v1/orders/{id}", anyone(http.HandlerFunc(s.get)))
	mux.Handle("POST /v1/orders", manager(http.HandlerFunc(s.create)))
	mux.Handle("PUT /v1/orders/{id}", manager(http.HandlerFunc(s.update)))
}

// fail answers err through apikit and logs the ones that are this service's own.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	e := apikit.Classify(err)
	if e.Status >= http.StatusInternalServerError {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path,
			"request_id", w.Header().Get(apikit.RequestIDHeader), "error", err)
	}
	apikit.Write(w, r, e)
}

func noStore(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }

// readTx is one snapshot: REPEATABLE READ, READ ONLY.
func (s *Service) readTx(ctx context.Context) (pgx.Tx, error) {
	return s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
}

// moment reads the rule inside tx and cuts now with it.
func (s *Service) moment(ctx context.Context, q Querier) (Moment, error) {
	rules, err := LoadRules(ctx, q)
	if err != nil {
		return Moment{}, err
	}
	return NewMoment(rules, s.clock()), nil
}

func scanRow(row pgx.Row) (Row, error) {
	var r Row
	err := row.Scan(&r.ID, &r.Code, &r.Customer, &r.Address, &r.DriverID, &r.DriverName, &r.DueBy,
		&r.Date, &r.Status, &r.DeliveredLate, &r.Items, &r.Notes, &r.UpdatedAt)
	return r, err
}

func scanOrders(rows pgx.Rows, m Moment) ([]Order, error) {
	defer rows.Close()
	var out []Order
	for rows.Next() {
		r, err := scanRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m.View(r))
	}
	return out, rows.Err()
}

// oneSQL reads one order; $2, when set, is the only driver whose order it may be.
const oneSQL = `SELECT ` + rowColumns + rowFrom + ` WHERE o.id = $1::uuid AND ($2::text IS NULL OR o.driver_id = $2::text::uuid)`

// readOne is the order id as the API shows it, or pgx.ErrNoRows.
func (s *Service) readOne(ctx context.Context, q Querier, id string, onlyDriver *string) (Order, error) {
	m, err := s.moment(ctx, q)
	if err != nil {
		return Order{}, err
	}
	r, err := scanRow(q.QueryRow(ctx, oneSQL, id, onlyDriver))
	if err != nil {
		return Order{}, err
	}
	return m.View(r), nil
}

// list is GET /v1/orders.
func (s *Service) list(w http.ResponseWriter, r *http.Request) {
	f, e := parseFilter(r.URL.Query())
	if e != nil {
		apikit.Write(w, r, e)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), listBudget)
	defer cancel()
	items, total, err := s.page(ctx, f)
	if err != nil {
		fail(w, r, err)
		return
	}
	noStore(w)
	apikit.JSON(w, http.StatusOK, collections.NewPage(items, total, f.Query))
}

func (s *Service) page(ctx context.Context, f filter) ([]Order, int, error) {
	tx, err := s.readTx(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	m, err := s.moment(ctx, tx)
	if err != nil {
		return nil, 0, err
	}
	args := f.args(m)
	var total int
	if err := tx.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := tx.Query(ctx, listSQL[f.sortKey()], append(args, f.Limit, f.Offset())...)
	if err != nil {
		return nil, 0, err
	}
	items, err := scanOrders(rows, m)
	return items, total, err
}

// get is GET /v1/orders/{id}: a manager reads any order, a driver only their own.
func (s *Service) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if e := noParameters(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	if !uuidForm.MatchString(id) {
		apikit.Write(w, r, apikit.NotFound())
		return
	}
	p, _ := auth.From(r.Context())
	var only *string
	if p.Role != auth.RoleManager {
		only = &p.ID
	}
	o, err := s.readOne(r.Context(), s.pool, id, only)
	if err != nil {
		fail(w, r, err)
		return
	}
	noStore(w)
	apikit.JSON(w, http.StatusOK, o)
}

// dates is GET /v1/orders/dates: the Day filter's options.
func (s *Service) dates(w http.ResponseWriter, r *http.Request) {
	if e := noParameters(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	rows, err := s.pool.Query(r.Context(),
		`SELECT to_char(date, 'YYYY-MM-DD') FROM orders GROUP BY date ORDER BY date DESC LIMIT 31`)
	if err != nil {
		fail(w, r, err)
		return
	}
	defer rows.Close()
	days := []string{}
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			fail(w, r, err)
			return
		}
		days = append(days, d)
	}
	if err := rows.Err(); err != nil {
		fail(w, r, err)
		return
	}
	noStore(w)
	apikit.JSON(w, http.StatusOK, map[string][]string{"items": days})
}

// nextCodeSQL is the allocation read: one above the highest #<number> in use.
// Only codes of at most ten digits count, so the next one fits twelve characters.
const nextCodeSQL = `SELECT COALESCE(max(substring(code from 2)::bigint), 1000) + 1 FROM orders WHERE code ~ '^#[0-9]{1,10}$'`

// nextCode is GET /v1/orders/next-code: a preview that reserves nothing.
func (s *Service) nextCode(w http.ResponseWriter, r *http.Request) {
	if e := noParameters(r); e != nil {
		apikit.Write(w, r, e)
		return
	}
	var n int64
	if err := s.pool.QueryRow(r.Context(), nextCodeSQL).Scan(&n); err != nil {
		fail(w, r, err)
		return
	}
	noStore(w)
	apikit.JSON(w, http.StatusOK, map[string]string{"code": "#" + itoa(n)})
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for ; n > 0; n /= 10 {
		i--
		b[i] = byte('0' + n%10)
	}
	return string(b[i:])
}

var errNoRows = errors.New("orders: no rows")
