package orders

import (
	"time"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

const (
	StatusWaiting   = "waiting"
	StatusAssigned  = "assigned"
	StatusDelivered = "delivered"
)

// Moment is one request's view of time and the rule, read once, so a list never
// mixes two instants.
type Moment struct {
	Today  string
	NowMin int
	Rules  Rules
}

// NewMoment cuts now in the business's zone.
func NewMoment(rules Rules, now time.Time) Moment {
	local := now.In(bizclock.Zone())
	return Moment{Today: bizclock.Day(local), NowMin: local.Hour()*60 + local.Minute(), Rules: rules}
}

// Row is one order as the SELECT of rowColumns reads it.
type Row struct {
	ID, Code, Customer, Address   string
	DriverID, DriverName, DueBy   *string
	Date, Status                  string
	DeliveredLate                 bool
	Items, Notes                  string
	UpdatedAt                     time.Time
}

// rowColumns is the column list every order read selects, in Row's order. The
// accounts join is aliased a, the orders table o.
const rowColumns = `o.id::text, o.code, o.customer, o.address, o.driver_id::text, a.name,
	to_char(o.due_by, 'HH24:MI'), to_char(o.date, 'YYYY-MM-DD'), o.status, o.delivered_late,
	o.items, o.notes, o.updated_at`

const rowFrom = ` FROM orders o LEFT JOIN accounts a ON a.id = o.driver_id`

// Order is the wire shape of services §2.7. Pointer fields are JSON null, never
// omitted.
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

// minuteOf reads "HH:MM" as a minute of the day.
func minuteOf(hhmm *string) *int {
	if hhmm == nil || len(*hhmm) != 5 {
		return nil
	}
	s := *hhmm
	m := int(s[0]-'0')*600 + int(s[1]-'0')*60 + int(s[3]-'0')*10 + int(s[4]-'0')
	return &m
}

// View is the order as the API answers it: status as stored, the late flag and
// minutesPast worked out by the one rule.
func (m Moment) View(r Row) Order {
	o := Order{
		ID: r.ID, Code: r.Code, Customer: r.Customer, Address: r.Address,
		DriverID: r.DriverID, DriverName: r.DriverName, DueBy: r.DueBy, Date: r.Date,
		Status: r.Status, Late: "ok", Items: r.Items, Notes: r.Notes, UpdatedAt: r.UpdatedAt,
	}
	if r.Status == StatusDelivered {
		if r.DeliveredLate {
			o.Late = "overdue"
		}
		return o
	}
	if late, past := Evaluate(r.Date, minuteOf(r.DueBy), m.Today, m.NowMin, m.Rules); late {
		o.Late, o.MinutesPast = "overdue", past
	}
	return o
}
