package dbx_test

import (
	"context"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ThanhNV121097/project-19560779/backend/internal/dbx"
	"github.com/ThanhNV121097/project-19560779/backend/migrations"
)

func TestMigrateAppliesOnceAndIsANoOpTheSecondTime(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := dbx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	for i := 0; i < 2; i++ {
		if err := dbx.Migrate(ctx, pool, migrations.FS); err != nil {
			t.Fatalf("run %d: %v", i+1, err)
		}
	}
	ups, err := fs.Glob(migrations.FS, "*.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n < len(ups) {
		t.Errorf("schema_migrations has %d rows for %d migration files", n, len(ups))
	}
}

func TestAMigrationThatFailsIsNotRecorded(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := dbx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	bad := fstest.MapFS{"29990101000000_broken.up.sql": {Data: []byte("SELECT * FROM table_that_does_not_exist;")}}
	if err := dbx.Migrate(ctx, pool, bad); err == nil {
		t.Fatal("a broken migration was accepted")
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM schema_migrations WHERE version = '29990101000000_broken'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Error("a failed migration was recorded as applied")
	}
}
