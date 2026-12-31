<<<<<<< refs/heads/feature/today-board-with-late-orders-flag-and-late-rule-ui
// Package orders holds the one late rule (BOARD-001): written once here, used
// by the board, the orders reads, the driver's stops and the report. Nothing
// in this file reads a clock or a request: "now" arrives as arguments, so a
// test pins it and no browser can move it.
=======
// Package orders owns the order's wire shape (view.go), the one late rule
// (late.go) and the driver's reads and writes (driver.go).
>>>>>>> refs/heads/main
package orders

import (
	"context"
	"fmt"
<<<<<<< refs/heads/feature/today-board-with-late-orders-flag-and-late-rule-ui
	"strconv"
=======
>>>>>>> refs/heads/main
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

<<<<<<< refs/heads/feature/today-board-with-late-orders-flag-and-late-rule-ui
// Rules is the late rule: grace after a deliver-by time, and the cut-off for
// an order with no time (minute of the day).
type Rules struct{ GraceMinutes, CutoffMin int }

// Clock is the moment "now" on the business's clock; a test passes a fixed one.
type Clock func() time.Time

// Querier is what the pool and a transaction both answer.
=======
// Rules is the late rule: minutes of grace after an order's time, and the
// minute of the day after which an order with no time is late.
type Rules struct{ GraceMinutes, CutoffMin int }

// Clock is the business's present moment; a test passes a fixed one.
type Clock func() time.Time

// Querier is what the pool and a transaction have in common.
>>>>>>> refs/heads/main
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

<<<<<<< refs/heads/feature/today-board-with-late-orders-flag-and-late-rule-ui
// MinuteOfDay is the whole minute of the day t shows on the business's clock;
// seconds are dropped (10:10:59 is 10:10).
func MinuteOfDay(t time.Time) int {
	t = t.In(bizclock.Zone())
	return t.Hour()*60 + t.Minute()
}

// ParseHM reads "HH:MM" as a minute of the day.
func ParseHM(s string) (int, bool) {
	if len(s) != 5 || s[2] != ':' {
		return 0, false
	}
	h, err1 := strconv.Atoi(s[:2])
	m, err2 := strconv.Atoi(s[3:])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
=======
// LoadRules is the one read of the settings row.
func LoadRules(ctx context.Context, q Querier) (Rules, error) {
	var grace int
	var cutoff string
	err := q.QueryRow(ctx,
		`SELECT grace_minutes, to_char(day_cutoff, 'HH24:MI') FROM settings WHERE id = 'rules'`).Scan(&grace, &cutoff)
	if err != nil {
		return Rules{}, fmt.Errorf("read the late rule: %w", err)
	}
	cut, ok := ParseMinutes(cutoff)
	if !ok {
		return Rules{}, fmt.Errorf("the late rule's cut-off %q is not a time", cutoff)
	}
	return Rules{GraceMinutes: grace, CutoffMin: cut}, nil
}

// ParseMinutes is the minute of the day of an "HH:MM" time.
func ParseMinutes(hhmm string) (int, bool) {
	var h, m int
	if len(hhmm) != 5 || hhmm[2] != ':' {
		return 0, false
	}
	if _, err := fmt.Sscanf(hhmm, "%02d:%02d", &h, &m); err != nil || h > 23 || m > 59 {
>>>>>>> refs/heads/main
		return 0, false
	}
	return h*60 + m, true
}

<<<<<<< refs/heads/feature/today-board-with-late-orders-flag-and-late-rule-ui
// Limit is the minute after which an order due at dueMin (nil: no time) is late.
func (r Rules) Limit(dueMin *int) int {
	if dueMin == nil {
		return r.CutoffMin
	}
	return *dueMin + r.GraceMinutes
}

// Evaluate is the verdict of an OPEN order dated date ("YYYY-MM-DD") with
// deliver-by minute dueMin (nil: none), when today is `today` and the clock
// reads nowMin. minutesPast is set only for a late order dated today: now minus
// the deliver-by time (or the cut-off), the grace not subtracted.
=======
// MinuteOf is the minute of the business's day a moment falls on; seconds are dropped.
func MinuteOf(t time.Time) int {
	t = t.In(bizclock.Zone())
	return t.Hour()*60 + t.Minute()
}

// limit is the minute after which an order is late: its time plus grace, or
// the day cut-off with no grace for an order with no time.
func limit(dueMin *int, r Rules) int {
	if dueMin != nil {
		return *dueMin + r.GraceMinutes
	}
	return r.CutoffMin
}

// Evaluate is the verdict on an OPEN order dated date: late, and by how many
// minutes past its time (not past its grace) when it is late today. An earlier
// date is always late and has no figure; a later one never is.
>>>>>>> refs/heads/main
func Evaluate(date string, dueMin *int, today string, nowMin int, r Rules) (late bool, minutesPast *int) {
	switch {
	case date < today:
		return true, nil
	case date > today:
		return false, nil
	}
<<<<<<< refs/heads/feature/today-board-with-late-orders-flag-and-late-rule-ui
	if nowMin <= r.Limit(dueMin) {
		return false, nil
	}
	from := r.CutoffMin
	if dueMin != nil {
		from = *dueMin
	}
	past := nowMin - from
	return true, &past
}

// DeliveredLate is the verdict stored at delivery: delivered on a later day
// than the order's, or after its limit on its own day. It is stored and never
// rewritten, so changing the rule later leaves old deliveries as they were.
=======
	if nowMin <= limit(dueMin, r) {
		return false, nil
	}
	base := r.CutoffMin
	if dueMin != nil {
		base = *dueMin
	}
	past := nowMin - base
	return true, &past
}

// DeliveredLate is the verdict stored at delivery: dated before the day it was
// delivered, or delivered after its limit on its own day.
>>>>>>> refs/heads/main
func DeliveredLate(date string, dueMin *int, deliveredAt time.Time, r Rules) bool {
	day := bizclock.Day(deliveredAt)
	switch {
	case date < day:
		return true
	case date > day:
		return false
	}
<<<<<<< refs/heads/feature/today-board-with-late-orders-flag-and-late-rule-ui
	return MinuteOfDay(deliveredAt) > r.Limit(dueMin)
}

// LoadRules is the one read of the settings row.
func LoadRules(ctx context.Context, q Querier) (Rules, error) {
	var r Rules
	err := q.QueryRow(ctx, `SELECT grace_minutes,
		extract(hour from day_cutoff)::integer * 60 + extract(minute from day_cutoff)::integer
		FROM settings WHERE id = 'rules'`).Scan(&r.GraceMinutes, &r.CutoffMin)
	if err != nil {
		return Rules{}, fmt.Errorf("read the late rule: %w", err)
	}
	return r, nil
}

// OnTimeRate is the share of delivered orders dated from..through (order
// date) that were not delivered late, as a whole percentage rounded half up;
// nil when none was delivered. The board and the weekly report both call it.
func OnTimeRate(ctx context.Context, q Querier, from, through string) (*int, error) {
	var ok, n int
	err := q.QueryRow(ctx, `SELECT count(*) FILTER (WHERE NOT delivered_late), count(*)
		FROM orders WHERE status = 'delivered' AND date BETWEEN $1::text::date AND $2::text::date`,
		from, through).Scan(&ok, &n)
	if err != nil {
		return nil, fmt.Errorf("on-time rate: %w", err)
	}
	if n == 0 {
		return nil, nil
	}
	rate := (200*ok + n) / (2 * n)
	return &rate, nil
=======
	return MinuteOf(deliveredAt) > limit(dueMin, r)
>>>>>>> refs/heads/main
}
