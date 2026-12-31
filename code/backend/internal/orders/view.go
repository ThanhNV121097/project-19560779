package orders

import (
	"context"
	"time"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

// The three states an order is stored in; the server alone moves it.
const (
	StatusWaiting   = "waiting"
	StatusAssigned  = "assigned"
	StatusDelivered = "delivered"
)

// Moment is one request's reading of the rule and the clock, so a list never
// mixes two instants.
type Moment struct {
	Today  string
	NowMin int
	Rules  Rules
}

// NewMoment reads the rule once and the clock at the same time.
func NewMoment(ctx context.Context, q Querier, clock Clock) (Moment, error) {
	r, err := LoadRules(ctx, q)
	if err != nil {
		return Moment{}, err
	}
	now := clock()
	return Moment{Today: bizclock.Day(now), NowMin: MinuteOf(now), Rules: r}, nil
}

// Order is the wire shape of an order; pointer fields are JSON null, never omitted.
type Order struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Customer    string    `json:"customer"`
	Address     string    `json:"address"`
	DriverID    *string   `json:"driverId"`
	DriverName  *string   `json:"driverName"`
	DueBy       *string   `json:"dueBy"`
	Date        string    `json:"date"`
	Status      string    `json:"status"`
	Late        string    `json:"late"`
	MinutesPast *int      `json:"minutesPast"`
	Items       string    `json:"items"`
	Notes       string    `json:"notes"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Row is the columns of the one SELECT every order read uses (see Columns).
type Row struct {
	ID, Code, Customer, Address string
	DriverID, DriverName, DueBy *string
	Date, Status                string
	DeliveredLate               bool
	Items, Notes                string
	UpdatedAt                   time.Time
}

// Columns and From are the SELECT list and join that Row is scanned from.
const (
	Columns = `o.id::text, o.code, o.customer, o.address, o.driver_id::text, a.name,
		to_char(o.due_by, 'HH24:MI'), to_char(o.date, 'YYYY-MM-DD'), o.status, o.delivered_late,
		o.items, o.notes, o.updated_at`
	From = `orders o LEFT JOIN accounts a ON a.id = o.driver_id`
)

// Dest is the scan targets of a Row, in the order of Columns.
func (r *Row) Dest() []any {
	return []any{&r.ID, &r.Code, &r.Customer, &r.Address, &r.DriverID, &r.DriverName, &r.DueBy,
		&r.Date, &r.Status, &r.DeliveredLate, &r.Items, &r.Notes, &r.UpdatedAt}
}

// DueMinutes is the row's deliver-by time as a minute of the day, nil for any time.
func (r Row) DueMinutes() *int {
	if r.DueBy == nil {
		return nil
	}
	if m, ok := ParseMinutes(*r.DueBy); ok {
		return &m
	}
	return nil
}

// Limit is the minute after which the row is late, for ordering.
func (m Moment) Limit(r Row) int { return limit(r.DueMinutes(), m.Rules) }

// View is the wire order: the late flag and minutes past come from the rule
// alone. A delivered order is overdue only when it was delivered late.
func (m Moment) View(r Row) Order {
	o := Order{
		ID: r.ID, Code: r.Code, Customer: r.Customer, Address: r.Address,
		DriverID: r.DriverID, DriverName: r.DriverName, DueBy: r.DueBy,
		Date: r.Date, Status: r.Status, Late: "ok", Items: r.Items, Notes: r.Notes,
		UpdatedAt: r.UpdatedAt,
	}
	if r.Status == StatusDelivered {
		if r.DeliveredLate {
			o.Late = "overdue"
		}
		return o
	}
	if late, past := Evaluate(r.Date, r.DueMinutes(), m.Today, m.NowMin, m.Rules); late {
		o.Late = "overdue"
		o.MinutesPast = past
	}
	return o
}
