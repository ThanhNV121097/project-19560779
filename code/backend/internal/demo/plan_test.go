package demo

import (
	"reflect"
	"testing"
	"time"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

func at(hour, minute int) time.Time {
	return time.Date(2026, 12, 31, hour, minute, 0, 0, bizclock.Zone())
}

func TestThePlanIsTheSameForTheSameDay(t *testing.T) {
	if !reflect.DeepEqual(plan(at(10, 0), 10, 18*60), plan(at(10, 0), 10, 18*60)) {
		t.Error("two plans of one day differ")
	}
}

func TestThePlanCoversTwoWeeksAndEveryState(t *testing.T) {
	orders := plan(at(10, 0), 10, 18*60)
	var first string
	states := map[string]int{}
	for _, o := range orders {
		if first == "" || o.date < first {
			first = o.date
		}
		states[o.status()]++
		if o.date > "2026-12-31" {
			t.Errorf("an order dated in the future: %s", o.date)
		}
	}
	if first != "2026-12-21" {
		t.Errorf("history starts %s, want the Monday of the previous week, 2026-12-21", first)
	}
	if states["delivered"] < 30 || states["assigned"] != 7 || states["waiting"] != 2 {
		t.Errorf("states %v", states)
	}
	var past, noTime int
	for _, o := range orders {
		if o.date == "2026-12-31" && o.status() == "assigned" {
			if o.dueBy >= 0 && o.dueBy+10 < 10*60 {
				past++
			}
			if o.dueBy < 0 {
				noTime++
			}
		}
	}
	if past != 2 || noTime != 1 {
		t.Errorf("%d assigned past their limit and %d with no time today", past, noTime)
	}
}

func TestEveryOrderIsConsistentAtEveryTimeOfDay(t *testing.T) {
	for minute := 0; minute < 24*60; minute += 7 {
		now := at(minute/60, minute%60)
		for _, o := range plan(now, 10, 18*60) {
			if o.dueBy < -1 || o.dueBy > 24*60-1 {
				t.Fatalf("%s: due %d", clock(minute), o.dueBy)
			}
			switch o.status() {
			case "waiting":
				if o.deliveredOn != "" {
					t.Fatalf("%s: a waiting order was delivered", clock(minute))
				}
			case "delivered":
				if o.deliveredAt < 0 || o.deliveredAt > 24*60-1 || o.updated.After(now) {
					t.Fatalf("%s: delivered at %d (%v) after now", clock(minute), o.deliveredAt, o.updated)
				}
			}
			if o.updated.After(now) {
				t.Fatalf("%s: written in the future (%v)", clock(minute), o.updated)
			}
		}
	}
}
