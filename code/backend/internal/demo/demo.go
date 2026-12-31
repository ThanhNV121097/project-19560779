// Package demo owns the made-up team and orders a new installation starts
// with, the late-rule row, and the manager's "Clear all data". Demo rows are
// written from Go, never from a migration, so they are dated from the day of
// loading, every row is flagged source = 'demo', and clear can remove them.
package demo

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-19560779/backend/internal/bizclock"
)

// Counts is what the three admin endpoints answer.
type Counts struct {
	Accounts int `json:"accounts"`
	Orders   int `json:"orders"`
}

// codeLock serialises everything that allocates order codes, loads and clears.
const codeLock = "SELECT pg_advisory_xact_lock(hashtext('orders.code'))"

type queryer interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func inTx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	// After a commit this fails with ErrTxClosed, which is the point: nothing is left to undo.
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// EnsureRules makes sure the one late-rule row exists, with the column
// defaults (grace 10, cut-off 18:00). It never overwrites a manager's change.
func EnsureRules(ctx context.Context, pool *pgxpool.Pool) error {
	return ensureRules(ctx, pool)
}

func ensureRules(ctx context.Context, ex execer) error {
	_, err := ex.Exec(ctx, "INSERT INTO settings (id) VALUES ('rules') ON CONFLICT (id) DO NOTHING")
	return err
}

// FirstStart loads the demo data once per installation: the flag row and the
// load are one transaction, so two instances booting together load it once and
// a failed load leaves the flag unset for the next boot. It reports whether it
// loaded. The flag stays after a clear, so a restart never fills it again.
func FirstStart(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	loaded := false
	err := inTx(ctx, pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			"INSERT INTO app_state (key, value) VALUES ('demo_first_start', 'done') ON CONFLICT (key) DO NOTHING")
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		if _, err := load(ctx, tx); err != nil {
			return err
		}
		loaded = true
		return nil
	})
	return loaded && err == nil, err
}

// Count is the number of demo rows per table.
func Count(ctx context.Context, pool *pgxpool.Pool) (Counts, error) {
	return count(ctx, pool)
}

func count(ctx context.Context, q queryer) (Counts, error) {
	var c Counts
	err := q.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM accounts WHERE source = 'demo'),
		(SELECT count(*) FROM orders WHERE source = 'demo')`).Scan(&c.Accounts, &c.Orders)
	return c, err
}

// Load puts the demo data back. When any demo row exists it adds nothing, so
// calling it twice is the same as calling it once. It does not consult the
// first-start flag.
func Load(ctx context.Context, pool *pgxpool.Pool) (Counts, error) {
	var c Counts
	err := inTx(ctx, pool, func(tx pgx.Tx) error {
		var err error
		c, err = load(ctx, tx)
		return err
	})
	return c, err
}

// Clear deletes every order and every made-up member, in one transaction,
// orders first so the driver foreign key never trips. The late rule, the flag
// and every account that can sign in stay. It answers how many it deleted.
func Clear(ctx context.Context, pool *pgxpool.Pool) (Counts, error) {
	var c Counts
	err := inTx(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, codeLock); err != nil {
			return err
		}
		orders, err := tx.Exec(ctx, "DELETE FROM orders")
		if err != nil {
			return err
		}
		accounts, err := tx.Exec(ctx, "DELETE FROM accounts WHERE source = 'demo'")
		if err != nil {
			return err
		}
		c = Counts{Accounts: int(accounts.RowsAffected()), Orders: int(orders.RowsAffected())}
		return nil
	})
	return c, err
}

func load(ctx context.Context, tx pgx.Tx) (Counts, error) {
	if _, err := tx.Exec(ctx, codeLock); err != nil {
		return Counts{}, err
	}
	var present bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM accounts WHERE source = 'demo')
		OR EXISTS (SELECT 1 FROM orders WHERE source = 'demo')`).Scan(&present); err != nil {
		return Counts{}, err
	}
	if present {
		return count(ctx, tx)
	}
	if err := ensureRules(ctx, tx); err != nil {
		return Counts{}, err
	}
	var grace, cutoff int
	if err := tx.QueryRow(ctx, `SELECT grace_minutes,
		(extract(hour FROM day_cutoff) * 60 + extract(minute FROM day_cutoff))::int
		FROM settings WHERE id = 'rules'`).Scan(&grace, &cutoff); err != nil {
		return Counts{}, err
	}
	ids, err := insertTeam(ctx, tx)
	if err != nil {
		return Counts{}, err
	}
	if err := insertOrders(ctx, tx, ids[1:], plan(bizclock.Now(), grace, cutoff)); err != nil {
		return Counts{}, err
	}
	return count(ctx, tx)
}

func insertTeam(ctx context.Context, tx pgx.Tx) ([]string, error) {
	ids := make([]string, 0, len(team))
	for _, m := range team {
		email := strings.ToLower(strings.Fields(m.name)[0]) + "@demo.example.com"
		var id string
		err := tx.QueryRow(ctx,
			"INSERT INTO accounts (name, email, role, source) VALUES ($1, $2, $3, 'demo') RETURNING id::text",
			m.name, email, m.role).Scan(&id)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

const insertOrder = `INSERT INTO orders
	(code, customer, address, driver_id, due_by, date, status, delivered_at, delivered_late,
	 items, notes, source, created_at, updated_at)
	VALUES ($1, $2, $3, $4::text::uuid, $5::text::time, $6::text::date, $7, $8, $9, $10, $11, 'demo', $12, $12)`

func insertOrders(ctx context.Context, tx pgx.Tx, driverIDs []string, orders []order) error {
	// The lock is held, so the highest code in use cannot move under us.
	var last int64
	if err := tx.QueryRow(ctx, `SELECT coalesce(max(substring(code FROM '^#([0-9]+)$')::bigint), 1000)
		FROM orders WHERE code ~ '^#[0-9]+$'`).Scan(&last); err != nil {
		return err
	}
	for i, o := range orders {
		var driver, due *string
		if o.driver >= 0 {
			driver = &driverIDs[o.driver]
		}
		if o.dueBy >= 0 {
			s := clock(o.dueBy)
			due = &s
		}
		var deliveredAt *time.Time
		if o.deliveredOn != "" {
			deliveredAt = &o.updated
		}
		p := places[o.place%len(places)]
		_, err := tx.Exec(ctx, insertOrder,
			fmt.Sprintf("#%d", last+1+int64(i)), p.customer, p.address, driver, due, o.date, o.status(),
			deliveredAt, o.late, items[o.place%len(items)], o.note, o.updated)
		if err != nil {
			return err
		}
	}
	return nil
}
