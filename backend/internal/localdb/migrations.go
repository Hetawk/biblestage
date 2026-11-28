package localdb

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

const latestMigration = 1

func migrate(ctx context.Context, database *sql.DB) error {
	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin SQLite migration transaction: %w", err)
	}
	defer transaction.Rollback()

	if _, err := transaction.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
		)
	`); err != nil {
		return fmt.Errorf("create SQLite migration table: %w", err)
	}

	var currentVersion int
	if err := transaction.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(version), 0) FROM schema_migrations
	`).Scan(&currentVersion); err != nil {
		return fmt.Errorf("read SQLite migration version: %w", err)
	}
	if currentVersion > latestMigration {
		return fmt.Errorf(
			"SQLite database schema version %d is newer than supported version %d",
			currentVersion,
			latestMigration,
		)
	}

	if currentVersion < 1 {
		initialSchema, err := migrationFiles.ReadFile("migrations/001_initial.sql")
		if err != nil {
			return fmt.Errorf("read initial SQLite migration: %w", err)
		}
		if _, err := transaction.ExecContext(ctx, string(initialSchema)); err != nil {
			return fmt.Errorf("apply initial SQLite migration: %w", err)
		}
		if _, err := transaction.ExecContext(ctx, `
			INSERT INTO schema_migrations (version) VALUES (1)
		`); err != nil {
			return fmt.Errorf("record initial SQLite migration: %w", err)
		}
	}

	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit SQLite migrations: %w", err)
	}
	return nil
}
