// Command api is the Runsheet backend: it applies the schema, then serves the
// JSON API behind the proxy that strips /api (routes here start at /v1).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThanhNV121097/project-19560779/backend/internal/apikit"
	"github.com/ThanhNV121097/project-19560779/backend/internal/auth"
	"github.com/ThanhNV121097/project-19560779/backend/internal/dbx"
	"github.com/ThanhNV121097/project-19560779/backend/internal/demo"
	"github.com/ThanhNV121097/project-19560779/backend/migrations"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := dbx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Before listening: /healthz answers 200 only on a database that is migrated
	// and holds the late rule.
	if err := dbx.Migrate(ctx, pool, migrations.FS); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	if err := demo.EnsureRules(ctx, pool); err != nil {
		return fmt.Errorf("late rule: %w", err)
	}
	// A broken demo loader must not take the site down: log it, and the next boot retries.
	if loaded, err := demo.FirstStart(ctx, pool); err != nil {
		slog.Error("demo data was not loaded", "error", err)
	} else if loaded {
		slog.Info("demo data loaded")
	}

	accounts, err := auth.New(pool)
	if err != nil {
		return fmt.Errorf("auth: %w", err)
	}
	if err := auth.EnsureStartingAccounts(ctx, pool, os.Getenv); err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              ":" + port(os.Getenv),
<<<<<<< refs/heads/feature/site-data-from-the-database-be
		Handler:           apikit.RequestID(apikit.PathGuard(routes(pool.Ping, pool))),
=======
		Handler:           apikit.RequestID(apikit.PathGuard(routes(pool.Ping, accounts.Mount))),
>>>>>>> refs/heads/main
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()

	slog.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

<<<<<<< refs/heads/feature/site-data-from-the-database-be
// routes is the whole API. Each story adds its handlers here, one line each.
func routes(ping func(context.Context) error, pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", apikit.Health(ping))
	demo.Mount(mux, pool, requireManager)
=======
// routes is the whole API. Each story adds its handlers here, one mount each.
func routes(ping func(context.Context) error, mounts ...func(*http.ServeMux)) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", apikit.Health(ping))
	for _, mount := range mounts {
		mount(mux)
	}
>>>>>>> refs/heads/main
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		apikit.Write(w, r, apikit.NotFound())
	})
	return mux
}

// requireManager stands in for the sign-in story's auth.RequireRole("manager")
// until it merges: with no session to read, every caller is unauthenticated.
// That story replaces this one argument in routes() and nothing else.
func requireManager(_ http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apikit.Write(w, r, apikit.Unauthenticated())
	})
}

// port is $PORT, else $APP_PORT, else 8080.
func port(getenv func(string) string) string {
	for _, k := range []string{"PORT", "APP_PORT"} {
		if v := getenv(k); v != "" {
			return v
		}
	}
	return "8080"
}
