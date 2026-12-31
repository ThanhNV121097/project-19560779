package demo

import (
	"fmt"
	"time"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

// member is one made-up person of the demo team. They have no password and
// can never sign in (ck_accounts_demo_no_password).
type member struct {
	name string
	role string
}

var team = []member{
	{"Mira Okafor", "manager"},
	{"Sam Whitfield", "driver"},
	{"Priya Nair", "driver"},
	{"Jonah Reyes", "driver"},
	{"Aisha Bello", "driver"},
	{"Leo Marchetti", "driver"},
	{"Nadia Kowalski", "driver"},
	{"Ben Achterberg", "driver"},
}

const drivers = 7 // team members after the manager

type place struct{ customer, address string }

var places = []place{
	{"Marlow Dental", "14 Harbour Street"},
	{"The Corner Bakery", "27 Orchard Road"},
	{"Greenfield Pharmacy", "5 Station Parade"},
	{"Northgate Library", "63 Northgate"},
	{"Harbour Print Co", "Unit 7, Foundry Yard"},
	{"Mill Lane Vets", "Unit 3, Mill Lane"},
	{"Bluebird Florist", "88 Kingsway"},
	{"Copperfield Books", "19 Bridge Street"},
	{"Orchard House Clinic", "2 Church Walk"},
	{"Parkside Nursery", "41 Park Avenue"},
	{"Kingsway Opticians", "92 Kingsway"},
	{"Brightwell Studios", "Unit 2, Foundry Yard"},
	{"Ash & Oak Joinery", "11 Sawmill Lane"},
	{"J. Okonkwo", "8 Willow Close"},
	{"The Allotment Shop", "33 Market Square"},
	{"R. Delacroix", "Flat 2, 9 Quarry Hill"},
	{"S. Whitaker", "120 High Street"},
	{"M. Tanaka", "7 Elm Row"},
	{"L. Fernandez", "25 Juniper Court"},
	{"D. Novak", "4 Priory Gardens"},
	{"Riverside Cafe", "3 Wharf Road"},
	{"Elm Tree Surgery", "16 Elm Tree Road"},
	{"Stonebridge Hardware", "52 Stonebridge Lane"},
	{"Quayside Bikes", "Unit 9, Quay Wharf"},
}

var items = []string{"1 parcel", "2 boxes", "3 bags", "1 envelope", "4 boxes", "1 box, fragile"}

// order is one demo order before it is written. Times are minutes of the
// business day; -1 means "none".
type order struct {
	date        string
	driver      int // index among the drivers, -1 = no driver
	dueBy       int
	deliveredOn string // "" = not delivered
	deliveredAt int
	late        bool
	place       int
	note        string
	updated     time.Time
}

func (o order) status() string {
	switch {
	case o.driver < 0:
		return "waiting"
	case o.deliveredOn != "":
		return "delivered"
	default:
		return "assigned"
	}
}

// planner holds the day being planned and the late rule read in the same
// transaction as the load.
type planner struct {
	now    time.Time
	today  string
	minute int // minute of the business day now
	grace  int
	cutoff int
	out    []order
	next   int // driver round-robin
}

// plan lays out the demo orders for the day of loading. It uses no random
// numbers: the same day and the same rule always give the same rows.
func plan(now time.Time, grace, cutoff int) []order {
	p := &planner{
		now: now, today: bizclock.Day(now), minute: now.Hour()*60 + now.Minute(),
		grace: grace, cutoff: cutoff,
	}
	p.history()
	p.carryOver()
	p.todayDelivered()
	p.todayOpen()
	return p.out
}

func addDays(day string, n int) string {
	t, err := time.ParseInLocation(time.DateOnly, day, bizclock.Zone())
	if err != nil {
		return day
	}
	return t.AddDate(0, 0, n).Format(time.DateOnly)
}

// daysSinceMonday is 0 on a Monday.
func daysSinceMonday(day string) int {
	t, err := time.ParseInLocation(time.DateOnly, day, bizclock.Zone())
	if err != nil {
		return 0
	}
	return (int(t.Weekday()) + 6) % 7
}

func clock(minute int) string { return fmt.Sprintf("%02d:%02d", minute/60, minute%60) }

func clamp(v, lo, hi int) int {
	if hi < lo {
		hi = lo
	}
	return min(max(v, lo), hi)
}

// past keeps a time inside today and before now; future keeps it at least
// half an hour ahead and before midnight.
func (p *planner) past(v int) int   { return clamp(v, 0, p.minute-1) }
func (p *planner) future(v int) int { return clamp(v, min(p.minute+30, 24*60-1), 24*60-1) }

// deliveredLate is the delivery verdict by the board's whole-minute rule: a
// later day than the order's is late; with a time, past time plus grace; with
// none, past the cut-off.
func (p *planner) deliveredLate(date string, dueBy int, deliveredOn string, deliveredAt int) bool {
	if deliveredOn != date {
		return true
	}
	if dueBy < 0 {
		return deliveredAt > p.cutoff
	}
	return deliveredAt > dueBy+p.grace
}

// opened is when an open order was written: 08:00 on its day, never in the future.
func (p *planner) opened(date string) time.Time {
	at, err := bizclock.At(date, "08:00")
	if err != nil || at.After(p.now) {
		return p.now.Truncate(time.Minute)
	}
	return at
}

func (p *planner) delivered(date string, dueBy int, on string, at, place int, driver int) {
	when, err := bizclock.At(on, clock(at))
	if err != nil {
		when = p.now
	}
	p.out = append(p.out, order{
		date: date, driver: driver, dueBy: dueBy, deliveredOn: on, deliveredAt: at,
		late: p.deliveredLate(date, dueBy, on, at), place: place, updated: when,
	})
}

func (p *planner) open(date string, driver, dueBy, place int, note string) {
	p.out = append(p.out, order{
		date: date, driver: driver, dueBy: dueBy, deliveredAt: -1, place: place, note: note,
		updated: p.opened(date),
	})
}

func (p *planner) driver() int {
	d := p.next % drivers
	p.next++
	return d
}

// history: the previous week and this week up to yesterday, all delivered,
// so both charts and the weekly report have data.
func (p *planner) history() {
	first := addDays(p.today, -daysSinceMonday(p.today)-7)
	seq := 0
	for i := 0; ; i++ {
		day := addDays(first, i)
		if day >= p.today {
			return
		}
		for k := 0; k < 3+i%4; k++ {
			due := 9*60 + 75*k
			at := due + seq%6
			if seq%7 == 3 {
				at = due + p.grace + 10 + seq*7%26
			}
			p.delivered(day, due, day, at, seq%len(places), seq%drivers)
			seq++
		}
	}
}

// carryOver: yesterday's two stragglers — one still open (late by the rule,
// so the board is never without a late order) and one delivered today.
func (p *planner) carryOver() {
	yesterday := addDays(p.today, -1)
	p.open(yesterday, 2, 15*60, 3, "")
	p.delivered(yesterday, 17*60, p.today, p.past(p.minute-20), 8, 1)
}

func (p *planner) todayDelivered() {
	for i, back := range []int{150, 120, 90} {
		due := p.past(p.minute - back)
		p.delivered(p.today, due, p.today, p.past(due+[]int{0, 3, 5}[i]), 10+i, p.driver())
	}
	due := p.past(p.minute - 180)
	p.delivered(p.today, due, p.today, p.past(due+35), 13, p.driver())
	p.delivered(p.today, -1, p.today, p.past(p.minute-60), 14, p.driver())
}

func (p *planner) todayOpen() {
	for i, ahead := range []int{45, 120, 210} {
		p.open(p.today, p.driver(), p.future(p.minute+ahead), 15+i, "")
	}
	p.open(p.today, p.driver(), -1, 18, "Ring the side bell; the front one is broken.")
	for i, back := range []int{45, 95} {
		p.open(p.today, p.driver(), p.past(p.minute-back), 19+i, "")
	}
	p.open(p.today, -1, p.future(p.minute+90), 21, "")
	p.open(p.today, -1, -1, 22, "")
}
