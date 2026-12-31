package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-19560779/backend/internal/password"
)

// EnsureStartingAccounts makes sure each <ROLE>_EMAIL / <ROLE>_PASSWORD pair in
// the environment is an owner account with that role: created when missing,
// its password and role set when they differ, nothing done when they already
// match or when either value is empty. The password is hashed like a sign-up's
// and never logged.
func EnsureStartingAccounts(ctx context.Context, pool *pgxpool.Pool, getenv func(string) string) error {
	for _, role := range []string{RoleManager, RoleDriver} {
		prefix := strings.ToUpper(role)
		email, plain := strings.ToLower(strings.TrimSpace(getenv(prefix+"_EMAIL"))), getenv(prefix+"_PASSWORD")
		if email == "" || plain == "" {
			continue
		}
		if _, d := checkEmail(email); d != nil {
			slog.Warn("starting account skipped: the email is not valid", "role", role)
			continue
		}
		if d := checkPassword(plain); d != nil {
			slog.Warn("starting account skipped: the password is not 8 to 100 characters", "role", role)
			continue
		}
		if err := ensureStarting(ctx, pool, role, email, plain); err != nil {
			return fmt.Errorf("starting %s account: %w", role, err)
		}
	}
	return nil
}

func ensureStarting(ctx context.Context, pool *pgxpool.Pool, role, email, plain string) error {
	var hash *string
	var current string
	err := pool.QueryRow(ctx, `SELECT role, password_hash FROM accounts WHERE email = $1`, email).Scan(&current, &hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil && hash != nil && current == role && password.Check(*hash, plain) {
		return nil
	}
	fresh, err := password.Hash(plain)
	if err != nil {
		return err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockRoles(ctx, tx); err != nil {
		return err
	}
	name := strings.ToUpper(role[:1]) + role[1:]
	if _, err := tx.Exec(ctx, `
		INSERT INTO accounts (name, email, role, password_hash) VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO UPDATE SET role = EXCLUDED.role, password_hash = EXCLUDED.password_hash, source = 'owner'`,
		name, email, role, fresh); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
