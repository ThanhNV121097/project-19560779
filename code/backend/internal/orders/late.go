<<<<<<< refs/heads/feature/manager-orders-add-edit-and-assign-to-drivers-ui
// Package orders owns the orders table: the manager's list, record, create,
// update and CSV export, and the one late rule every order read applies.
=======
// Package orders owns the order's wire shape (view.go), the one late rule
// (late.go) and the driver's reads and writes (driver.go).
>>>>>>> refs/heads/main
package orders

import (
	"context"
<<<<<<< refs/heads/feature/manager-orders-add-edit-and-assign-to-drivers-ui
	"errors"
=======
	"fmt"
>>>>>>> refs/heads/main
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

<<<<<<< refs/heads/feature/manager-orders-add-edit-and-assign-to-drivers-ui
// Rules is the late rule as numbers: grace in minutes, and the day cut-off as a
// minute of the day.
type Rules struct{ GraceMinutes, CutoffMin int }

// Clock is the business's now; tests pass a fixed one.
type Clock func() time.Time

// defaultRules is what the settings row holds before anyone changes it.
var defaultRules = Rules{GraceMinutes: 10, CutoffMin: 18 * 60}

// Querier is what the pool and a transaction share.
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

<<<<<<< refs/heads/feature/manager-orders-add-edit-and-assign-to-drivers-ui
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
<<<<<<< refs/heads/feature/manager-orders-add-edit-and-assign-to-drivers-ui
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
<<<<<<< refs/heads/feature/manager-orders-add-edit-and-assign-to-drivers-ui
	local := deliveredAt.In(bizclock.Zone())
	now := local.Hour()*60 + local.Minute()
	limit := r.CutoffMin
	if dueMin != nil {
		limit = *dueMin + r.GraceMinutes
	}
	return now > limit
=======
	return MinuteOf(deliveredAt) > limit(dueMin, r)
>>>>>>> refs/heads/main
}
