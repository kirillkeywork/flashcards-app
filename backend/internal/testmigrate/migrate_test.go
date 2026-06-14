//go:build integration

package testmigrate_test

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestMigrationsUpDown verifies all 9 migrations apply and revert cleanly (DoD T01).
func TestMigrationsUpDown(t *testing.T) {
	ctx := context.Background()

	pgc, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:16-alpine"),
		postgres.WithDatabase("flashcards_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2)),
	)
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}
	t.Cleanup(func() { _ = pgc.Terminate(ctx) })

	dsn, err := pgc.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("get connection string: %v", err)
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	driver, err := migratepostgres.WithInstance(db, &migratepostgres.Config{})
	if err != nil {
		t.Fatalf("create migrate driver: %v", err)
	}

	_, src, _, _ := runtime.Caller(0)
	migrationsPath := filepath.Join(filepath.Dir(src), "../../../../migrations")
	sourceURL := fmt.Sprintf("file://%s", migrationsPath)

	m, err := migrate.NewWithDatabaseInstance(sourceURL, "postgres", driver)
	if err != nil {
		t.Fatalf("create migrator: %v", err)
	}

	t.Run("up", func(t *testing.T) {
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			t.Fatalf("migrate up: %v", err)
		}
		assertTableExists(t, db, "learners")
		assertTableExists(t, db, "refresh_tokens")
		assertTableExists(t, db, "sets")
		assertTableExists(t, db, "cards")
		assertTableExists(t, db, "sides")
		assertTableExists(t, db, "share_links")
		assertTableExists(t, db, "conflict_copies")
		assertTableExists(t, db, "review_marks")
		assertTableExists(t, db, "processed_mutations")
	})

	t.Run("down", func(t *testing.T) {
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			t.Fatalf("migrate down: %v", err)
		}
		assertTableAbsent(t, db, "learners")
		assertTableAbsent(t, db, "processed_mutations")
	})
}

func assertTableExists(t *testing.T, db *sql.DB, table string) {
	t.Helper()
	var exists bool
	err := db.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM information_schema.tables WHERE table_name=$1 AND table_schema='public')`,
		table,
	).Scan(&exists)
	if err != nil || !exists {
		t.Errorf("expected table %q to exist after migrate up", table)
	}
}

func assertTableAbsent(t *testing.T, db *sql.DB, table string) {
	t.Helper()
	var exists bool
	err := db.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM information_schema.tables WHERE table_name=$1 AND table_schema='public')`,
		table,
	).Scan(&exists)
	if err != nil || exists {
		t.Errorf("expected table %q to be absent after migrate down", table)
	}
}
