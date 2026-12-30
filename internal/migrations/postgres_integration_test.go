package migrations

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestPostgresMigrationLifecycle(t *testing.T) {
	dsn := os.Getenv("JARVIS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("JARVIS_TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("connect to dedicated test database: %v", err)
	}
	runner := Runner{DB: db, Dir: filepath.Join("..", "..", "migrations")}

	if err := runner.Up(ctx); err != nil {
		t.Fatalf("first up: %v", err)
	}
	if err := runner.Up(ctx); err != nil {
		t.Fatalf("second up should be idempotent: %v", err)
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected two applied migrations, got %d", count)
	}
	for _, table := range []string{"users", "auth_sessions", "sessions", "messages", "audit_events", "api_rate_limits"} {
		var exists bool
		err := db.QueryRowContext(ctx,
			"SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = $1)",
			table).Scan(&exists)
		if err != nil {
			t.Fatal(err)
		}
		if !exists {
			t.Errorf("expected table %q to exist after up", table)
		}
	}
	if err := runner.Down(ctx); err != nil {
		t.Fatalf("rollback latest rate-limit migration: %v", err)
	}
	var rateLimitsExists bool
	if err := db.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = 'api_rate_limits')").Scan(&rateLimitsExists); err != nil {
		t.Fatal(err)
	}
	if rateLimitsExists {
		t.Fatal("api_rate_limits table still exists after its rollback")
	}
	var usersExists bool
	if err := db.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = 'users')").Scan(&usersExists); err != nil {
		t.Fatal(err)
	}
	if !usersExists {
		t.Fatal("initial schema was unexpectedly removed by one rollback")
	}
	if err := runner.Down(ctx); err != nil {
		t.Fatalf("rollback initial schema: %v", err)
	}
	if err := db.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = 'users')").Scan(&usersExists); err != nil {
		t.Fatal(err)
	}
	if usersExists {
		t.Fatal("users table still exists after rolling back both migrations")
	}
	if err := runner.Up(ctx); err != nil {
		t.Fatalf("reapply after rollback: %v", err)
	}
}
