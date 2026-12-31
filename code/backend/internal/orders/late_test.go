package orders

import (
	"testing"
	"time"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

func ptr(n int) *int { return &n }

func TestEvaluate(t *testing.T) {
	r := Rules{GraceMinutes: 10, CutoffMin: 18 * 60}
	cases := []struct {
		name   string
		date   string
		due    *int
		now    int
		late   bool
		past   int // 0 = nil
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
	}
	for _, c := range cases {
		if got := DeliveredLate(c.date, c.due, c.at, r); got != c.late {
			t.Errorf("%s: late = %v, want %v", c.name, got, c.late)
		}
	}
}

func TestParseMinutes(t *testing.T) {
	for in, want := range map[string]int{"00:00": 0, "09:05": 545, "23:59": 1439} {
		if got, ok := ParseMinutes(in); !ok || got != want {
			t.Errorf("ParseMinutes(%q) = %d, %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "9:00", "24:00", "12:60", "ab:cd", "18:00:00"} {
		if _, ok := ParseMinutes(in); ok {
			t.Errorf("ParseMinutes(%q) accepted", in)
		}
	}
}
