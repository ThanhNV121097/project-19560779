package orders

import (
	"testing"
	"time"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

<<<<<<< refs/heads/feature/manager-orders-add-edit-and-assign-to-drivers-ui
=======
var fixture = Rules{GraceMinutes: 10, CutoffMin: 18 * 60}

func mins(h, m int) int { return h*60 + m }

func ptr(n int) *int { return &n }

const today = "2026-12-31"

>>>>>>> refs/heads/main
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
	}
}

func TestEvaluateScenarios(t *testing.T) {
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

func TestMinuteOfDropsSeconds(t *testing.T) {
	// SC-12 and SC-13: 10:10:59 counts as 10:10, 10:11:00 as 10:11.
	zone := time.FixedZone("ICT", 7*3600)
	not := time.Date(2026, 12, 31, 10, 10, 59, 0, zone)
	now := time.Date(2026, 12, 31, 10, 11, 0, 0, zone)
	if late, _ := Evaluate(today, ptr(600), today, MinuteOf(not), fixture); late {
		t.Error("10:10:59 must not be late")
	}
	if late, past := Evaluate(today, ptr(600), today, MinuteOf(now), fixture); !late || *past != 11 {
		t.Errorf("10:11:00 must be late with +11, got %v %v", late, past)
	}
}

func TestDeliveredLate(t *testing.T) {
	r := Rules{GraceMinutes: 10, CutoffMin: 18 * 60}
	at := func(day, clock string) time.Time {
		m, err := bizclock.At(day, clock)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	cases := []struct {
		name string
		date string
		due  *int
		at   time.Time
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
		{"SC-16 dated the 31st, delivered 00:30 on the 31st", "2026-12-31", ptr(60), time.Date(2026, 12, 30, 17, 30, 0, 0, time.UTC), false},
	}
	for _, c := range cases {
		if got := DeliveredLate(c.date, c.due, c.at, r); got != c.late {
			t.Errorf("%s: late = %v, want %v", c.name, got, c.late)
		}
	}
}

func TestParseMinutes(t *testing.T) {
	for in, want := range map[string]int{"00:00": 0, "09:05": 545, "18:00": 1080, "23:59": 1439} {
		if got, ok := ParseMinutes(in); !ok || got != want {
			t.Errorf("ParseMinutes(%q) = %d, %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "9:00", "24:00", "25:00", "12:60", "ab:cd", "18:00:00", "18-00"} {
		if _, ok := ParseMinutes(in); ok {
			t.Errorf("ParseMinutes(%q) accepted", in)
		}
	}
}
