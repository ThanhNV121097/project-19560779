// Package orders owns the orders table: the manager's list, record, create,
// update and CSV export, and the one late rule every order read applies.
package orders

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

// Rules is the late rule as numbers: grace in minutes, and the day cut-off as a
// minute of the day.
type Rules struct{ GraceMinutes, CutoffMin int }

// Clock is the business's now; tests pass a fixed one.
type Clock func() time.Time

// defaultRules is what the settings row holds before anyone changes it.
var defaultRules = Rules{GraceMinutes: 10, CutoffMin: 18 * 60}

// Querier is what the pool and a transaction share.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// LoadRules reads the one settings row. A database with no row yet answers the
// defaults the row is created with.
func LoadRules(ctx context.Context, q Querier) (Rules, error) {
	var r Rules
	err := q.QueryRow(ctx, `SELECT grace_minutes,
		extract(hour from day_cutoff)::integer * 60 + extract(minute from day_cutoff)::integer
		FROM settings WHERE id = 'rules'`).Scan(&r.GraceMinutes, &r.CutoffMin)
	if errors.Is(err, pgx.ErrNoRows) {
		return defaultRules, nil
	}
	return r, err
}

// Evaluate is the verdict on an OPEN order dated date with deliver-by dueMin
// (nil: no time), on the day today at minute nowMin. Whole minutes of the day,
// never a time plus an interval, which wraps at midnight. minutesPast is set
// only for a late order of today and counts from the deliver-by time (or the
// cut-off), without the grace.
//
// Its SQL twin is is_open_late (migration 20260105000000).
func Evaluate(date string, dueMin *int, today string, nowMin int, r Rules) (late bool, minutesPast *int) {
	switch {
	case date < today:
		return true, nil
	case date > today:
		return false, nil
	}
	limit, from := r.CutoffMin, r.CutoffMin
	if dueMin != nil {
		limit, from = *dueMin+r.GraceMinutes, *dueMin
	}
	if nowMin <= limit {
		return false, nil
	}
	past := nowMin - from
	return true, &past
}

// DeliveredLate is the verdict stored at delivery: the order is late when it
// is dated before the day it was delivered, or delivered after its limit that
// day. The day and the minute are the business's.
func DeliveredLate(date string, dueMin *int, deliveredAt time.Time, r Rules) bool {
	day := bizclock.Day(deliveredAt)
	switch {
	case date < day:
		return true
	case date > day:
		return false
	}
	local := deliveredAt.In(bizclock.Zone())
	now := local.Hour()*60 + local.Minute()
	limit := r.CutoffMin
	if dueMin != nil {
		limit = *dueMin + r.GraceMinutes
	}
	return now > limit
}
