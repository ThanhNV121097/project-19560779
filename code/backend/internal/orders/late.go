// Package orders holds the one late rule (BOARD-001): written once here, used
// by the board, the orders reads, the driver's stops and the report. Nothing
// in this file reads a clock or a request: "now" arrives as arguments, so a
// test pins it and no browser can move it.
package orders

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

// Rules is the late rule: grace after a deliver-by time, and the cut-off for
// an order with no time (minute of the day).
type Rules struct{ GraceMinutes, CutoffMin int }

// Clock is the moment "now" on the business's clock; a test passes a fixed one.
type Clock func() time.Time

// Querier is what the pool and a transaction both answer.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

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
		return 0, false
	}
	return h*60 + m, true
}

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
func Evaluate(date string, dueMin *int, today string, nowMin int, r Rules) (late bool, minutesPast *int) {
	switch {
	case date < today:
		return true, nil
	case date > today:
		return false, nil
	}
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
func DeliveredLate(date string, dueMin *int, deliveredAt time.Time, r Rules) bool {
	day := bizclock.Day(deliveredAt)
	switch {
	case date < day:
		return true
	case date > day:
		return false
	}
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
}
