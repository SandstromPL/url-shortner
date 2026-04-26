package db

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool is the shared connection pool used by all handlers.
// pgxpool is concurrency-safe — share one across the whole app.
var Pool *pgxpool.Pool

// Connect initialises the PostgreSQL connection pool from DB_URL env var.
// Call this once at startup in main.go.
func Connect() error {
	dsn := os.Getenv("DB_URL")
	if dsn == "" {
		return fmt.Errorf("DB_URL env variable is not set")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return fmt.Errorf("failed to create DB pool: %w", err)
	}

	// Ping to confirm the database is reachable
	if err := pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("failed to ping DB: %w", err)
	}

	Pool = pool
	return nil
}

// Close releases the shared pool if it exists.
func Close() {
	if Pool != nil {
		Pool.Close()
		Pool = nil
	}
}

// RunMigrations reads and executes all SQL files in the migrations/ directory.
// This is a simple approach — for production you'd use golang-migrate or Atlas.
func RunMigrations() error {
	migrations := []string{
		"migrations/001_create_users.sql",
		"migrations/002_create_links.sql",
		"migrations/003_create_clicks.sql",
	}

	for _, file := range migrations {
		sql, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("reading migration %s: %w", file, err)
		}
		if _, err := Pool.Exec(context.Background(), string(sql)); err != nil {
			return fmt.Errorf("running migration %s: %w", file, err)
		}
	}
	return nil
}
