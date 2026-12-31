package orders

import (
	"testing"
	"time"
<<<<<<< refs/heads/feature/today-board-with-late-orders-flag-and-late-rule-ui
)

var fixture = Rules{GraceMinutes: 10, CutoffMin: 18 * 60}

func mins(h, m int) int { return h*60 + m }

func ptr(n int) *int { return &n }

const today = "2026-12-31"

func TestEvaluate(t *testing.T) {
	cases := []struct {
		name     string
		date     string
		due      *int
		now      int
		wantLate bool
		wantPast *int
	}{
		{"SC-1 due 10:00 at 10:10", today, ptr(mins(10, 0)), mins(10, 10), false, nil},
		{"SC-2 due 10:00 at 10:11", today, ptr(mins(10, 0)), mins(10, 11), true, ptr(11)},
		{"SC-3 no time at 17:59", today, nil, mins(17, 59), false, nil},
		{"SC-4 no time at 18:01", today, nil, mins(18, 1), true, ptr(1)},
		{"SC-5 yesterday at 08:00", "2026-12-30", nil, mins(8, 0), true, nil},
		{"SC-5 yesterday with a time", "2026-12-30", ptr(mins(23, 0)), mins(8, 0), true, nil},
		{"SC-6 tomorrow, any time", "2027-01-01", ptr(mins(0, 0)), mins(23, 59), false, nil},
		{"SC-14 no time at 18:05", today, nil, mins(18, 5), true, ptr(5)},
		{"SC-15 yesterday has no figure", "2026-12-30", ptr(mins(10, 0)), mins(11, 0), true, nil},
		{"at the cut-off minute", today, nil, mins(18, 0), false, nil},
		{"due 23:50 with 240 grace does not wrap", today, ptr(mins(23, 50)), mins(23, 59), false, nil},
		{"cut-off 00:00 at 00:01", today, nil, mins(0, 1), true, ptr(1)},
	}
	for _, c := range cases {
		r := fixture
		switch c.name {
		case "due 23:50 with 240 grace does not wrap":
			r.GraceMinutes = 240
		case "cut-off 00:00 at 00:01":
			r.CutoffMin = 0
		}
		late, past := Evaluate(c.date, c.due, today, c.now, r)
		if late != c.wantLate {
			t.Errorf("%s: late %v, want %v", c.name, late, c.wantLate)
		}
		if (past == nil) != (c.wantPast == nil) || (past != nil && *past != *c.wantPast) {
			t.Errorf("%s: minutesPast %v, want %v", c.name, past, c.wantPast)
		}
	}
}

func TestRaisingTheGraceClearsABorderlineOrder(t *testing.T) {
	// SC-9: due 10:00, now 10:15.
	if late, _ := Evaluate(today, ptr(mins(10, 0)), today, mins(10, 15), fixture); !late {
		t.Fatal("with grace 10 the order should be late")
	}
	raised := Rules{GraceMinutes: 20, CutoffMin: fixture.CutoffMin}
	if late, _ := Evaluate(today, ptr(mins(10, 0)), today, mins(10, 15), raised); late {
		t.Error("with grace 20 the order should not be late")
	}
}

func TestMinuteOfDayDropsSeconds(t *testing.T) {
	// SC-12 and SC-13: 10:10:59 counts as 10:10, 10:11:00 as 10:11.
	zone := time.FixedZone("ICT", 7*3600)
	not := time.Date(2026, 12, 31, 10, 10, 59, 0, zone)
	now := time.Date(2026, 12, 31, 10, 11, 0, 0, zone)
	if late, _ := Evaluate(today, ptr(600), today, MinuteOfDay(not), fixture); late {
		t.Error("10:10:59 must not be late")
	}
	if late, past := Evaluate(today, ptr(600), today, MinuteOfDay(now), fixture); !late || *past != 11 {
		t.Errorf("10:11:00 must be late with +11, got %v %v", late, past)
=======

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

func ptr(n int) *int { return &n }

func TestEvaluate(t *testing.T) {
	r := Rules{GraceMinutes: 10, CutoffMin: 18 * 60}
	cases := []struct {
		name string
		date string
		due  *int
		now  int
		late bool
		past int // 0 = nil
	}{
		{"at its time", "2026-12-31", ptr(600), 600, false, 0},
		{"inside the grace", "2026-12-31", ptr(600), 610, false, 0},
		{"one past the grace", "2026-12-31", ptr(600), 611, true, 11},
		{"25 past", "2026-12-31", ptr(600), 625, true, 25},
		{"no time before the cut-off", "2026-12-31", nil, 1079, false, 0},
		{"no time at the cut-off", "2026-12-31", nil, 1080, false, 0},
		{"no time after the cut-off", "2026-12-31", nil, 1105, true, 25},
		{"an earlier day is late, with no figure", "2026-12-30", ptr(600), 480, true, 0},
		{"a later day is never late", "2027-01-01", ptr(0), 1400, false, 0},
	}
	for _, c := range cases {
		late, past := Evaluate(c.date, c.due, "2026-12-31", c.now, r)
		if late != c.late {
			t.Errorf("%s: late = %v, want %v", c.name, late, c.late)
		}
		switch {
		case c.past == 0 && past != nil:
			t.Errorf("%s: minutesPast = %d, want none", c.name, *past)
		case c.past != 0 && (past == nil || *past != c.past):
			t.Errorf("%s: minutesPast = %v, want %d", c.name, past, c.past)
		}
>>>>>>> refs/heads/main
	}
}

func TestDeliveredLate(t *testing.T) {
<<<<<<< refs/heads/feature/today-board-with-late-orders-flag-and-late-rule-ui
	zone := time.FixedZone("ICT", 7*3600)
	at := func(day, h, m int) time.Time { return time.Date(2026, 12, day, h, m, 0, 0, zone) }
=======
	r := Rules{GraceMinutes: 10, CutoffMin: 18 * 60}
	at := func(day, clock string) time.Time {
		m, err := bizclock.At(day, clock)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
>>>>>>> refs/heads/main
	cases := []struct {
		name string
		date string
		due  *int
		at   time.Time
<<<<<<< refs/heads/feature/today-board-with-late-orders-flag-and-late-rule-ui
		want bool
	}{
		{"SC-7 due 10:00 delivered 10:30", today, ptr(600), at(31, 10, 30), true},
		{"SC-8 due 10:00 delivered 10:05", today, ptr(600), at(31, 10, 5), false},
		{"at the limit minute", today, ptr(600), at(31, 10, 10), false},
		{"no time, after the cut-off", today, nil, at(31, 18, 1), true},
		{"no time, before the cut-off", today, nil, at(31, 17, 59), false},
		{"delivered a day later", "2026-12-30", nil, at(31, 8, 0), true},
		{"delivered a day early", "2027-01-01", nil, at(31, 8, 0), false},
	}
	for _, c := range cases {
		if got := DeliveredLate(c.date, c.due, c.at, fixture); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
=======
		late bool
	}{
		{"10:30 against 10:00 and 10 grace", "2026-12-31", ptr(600), at("2026-12-31", "10:30"), true},
		{"10:05 against 10:00", "2026-12-31", ptr(600), at("2026-12-31", "10:05"), false},
		{"10:10:59 is still the minute 10:10", "2026-12-31", ptr(600), at("2026-12-31", "10:10").Add(59 * time.Second), false},
		{"dated yesterday, delivered at 08:00", "2026-12-30", ptr(600), at("2026-12-31", "08:00"), true},
		{"dated tomorrow, delivered early", "2027-01-01", ptr(600), at("2026-12-31", "23:00"), false},
		{"no time, after the cut-off", "2026-12-31", nil, at("2026-12-31", "18:01"), true},
		{"no time, at the cut-off", "2026-12-31", nil, at("2026-12-31", "18:00"), false},
		// 17:30 UTC on the 30th is half past midnight on the 31st at the business.
		{"the delivery day is the business's", "2026-12-30", ptr(600), time.Date(2026, 12, 30, 17, 30, 0, 0, time.UTC), true},
	}
	for _, c := range cases {
		if got := DeliveredLate(c.date, c.due, c.at, r); got != c.late {
			t.Errorf("%s: late = %v, want %v", c.name, got, c.late)
>>>>>>> refs/heads/main
		}
	}
}

<<<<<<< refs/heads/feature/today-board-with-late-orders-flag-and-late-rule-ui
func TestTheDeliveryDayIsCutInTheBusinessZone(t *testing.T) {
	// SC-16: 17:30 UTC on 30 Dec is 00:30 on 31 Dec in Ho Chi Minh City.
	utc := time.Date(2026, 12, 30, 17, 30, 0, 0, time.UTC)
	if DeliveredLate("2026-12-31", ptr(0), utc, Rules{GraceMinutes: 60, CutoffMin: 1080}) {
		t.Error("an order dated 31 Dec delivered at 00:30 on 31 Dec is on time")
	}
	if !DeliveredLate("2026-12-30", nil, utc, fixture) {
		t.Error("an order dated 30 Dec delivered on 31 Dec is late")
	}
}

func TestParseHM(t *testing.T) {
	for in, want := range map[string]int{"00:00": 0, "18:00": 1080, "23:59": 1439} {
		if got, ok := ParseHM(in); !ok || got != want {
			t.Errorf("%q: %d %v", in, got, ok)
		}
	}
	for _, bad := range []string{"", "25:00", "9:00", "24:00", "18:00:00", "18-00", "ab:cd", "12:60"} {
		if _, ok := ParseHM(bad); ok {
			t.Errorf("%q should not parse", bad)
=======
func TestParseMinutes(t *testing.T) {
	for in, want := range map[string]int{"00:00": 0, "09:05": 545, "23:59": 1439} {
		if got, ok := ParseMinutes(in); !ok || got != want {
			t.Errorf("ParseMinutes(%q) = %d, %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "9:00", "24:00", "12:60", "ab:cd", "18:00:00"} {
		if _, ok := ParseMinutes(in); ok {
			t.Errorf("ParseMinutes(%q) accepted", in)
>>>>>>> refs/heads/main
		}
	}
}
