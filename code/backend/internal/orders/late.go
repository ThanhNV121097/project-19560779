// Package orders owns the order's wire shape (view.go), the one late rule
// (late.go), the driver's reads and writes (driver.go) and the manager's list,
// record, create, update and CSV export.
package orders

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

// Rules is the late rule: minutes of grace after an order's time, and the
// minute of the day after which an order with no time is late.
type Rules struct{ GraceMinutes, CutoffMin int }

// Clock is the business's present moment; a test passes a fixed one.
type Clock func() time.Time

// Querier is what the pool and a transaction have in common.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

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
		return 0, false
	}
	return h*60 + m, true
}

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

// Limit is limit for callers outside the package (the board's late-now sort).
func (r Rules) Limit(dueMin *int) int { return limit(dueMin, r) }

// Evaluate is the verdict on an OPEN order dated date: late, and by how many
// minutes past its time (not past its grace) when it is late today. An earlier
// date is always late and has no figure; a later one never is.
func Evaluate(date string, dueMin *int, today string, nowMin int, r Rules) (late bool, minutesPast *int) {
	switch {
	case date < today:
		return true, nil
	case date > today:
		return false, nil
	}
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
// delivered, or delivered after its limit on its own day. It is stored and
// never rewritten, so a later change of the rule leaves old deliveries as they were.
func DeliveredLate(date string, dueMin *int, deliveredAt time.Time, r Rules) bool {
	day := bizclock.Day(deliveredAt)
	switch {
	case date < day:
		return true
	case date > day:
		return false
	}
	return MinuteOf(deliveredAt) > limit(dueMin, r)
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
