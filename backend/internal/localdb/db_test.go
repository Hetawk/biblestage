package localdb

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenCreatesPrivateWALDatabaseAndAppliesMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "biblestage.sqlite")
	database, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer database.Close()

	var journalMode string
	if err := database.QueryRowContext(context.Background(), "PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatalf("read journal mode: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal mode = %q, want wal", journalMode)
	}

	var foreignKeys int
	if err := database.QueryRowContext(context.Background(), "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		t.Fatalf("read foreign key setting: %v", err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d, want 1", foreignKeys)
	}

	var version int
	if err := database.QueryRowContext(
		context.Background(),
		"SELECT MAX(version) FROM schema_migrations",
	).Scan(&version); err != nil {
		t.Fatalf("read schema version: %v", err)
	}
	if version != latestMigration {
		t.Fatalf("schema version = %d, want %d", version, latestMigration)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat database file: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("database permissions = %04o, want 0600", got)
	}
	directoryInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatalf("stat database directory: %v", err)
	}
	if got := directoryInfo.Mode().Perm(); got != 0o700 {
		t.Fatalf("database directory permissions = %04o, want 0700", got)
	}
}

func TestOpenIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "biblestage.sqlite")
	first, err := Open(path)
	if err != nil {
		t.Fatalf("first Open() error = %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	second, err := Open(path)
	if err != nil {
		t.Fatalf("second Open() error = %v", err)
	}
	defer second.Close()

	var migrationCount int
	if err := second.QueryRowContext(
		context.Background(),
		"SELECT COUNT(*) FROM schema_migrations",
	).Scan(&migrationCount); err != nil {
		t.Fatalf("count migrations: %v", err)
	}
	if migrationCount != 1 {
		t.Fatalf("migration count = %d, want 1", migrationCount)
	}
}

func TestOpenCompletesTablesCreatedByDesktopLibrary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "biblestage.sqlite")
	preexisting, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("create desktop library database: %v", err)
	}
	_, err = preexisting.Exec(`
		CREATE TABLE licenses (
			id TEXT PRIMARY KEY NOT NULL,
			name TEXT NOT NULL,
			holder TEXT NOT NULL DEFAULT '',
			offline_allowed INTEGER NOT NULL DEFAULT 0,
			redistribution_allowed INTEGER NOT NULL DEFAULT 0,
			attribution_text TEXT NOT NULL DEFAULT '',
			source_url TEXT NOT NULL DEFAULT '',
			notes TEXT NOT NULL DEFAULT ''
		);
		CREATE TABLE translations (
			id TEXT PRIMARY KEY NOT NULL,
			name TEXT NOT NULL,
			abbreviation TEXT NOT NULL DEFAULT '',
			language TEXT NOT NULL,
			provider TEXT NOT NULL,
			provider_ref TEXT NOT NULL DEFAULT '',
			install_status TEXT NOT NULL DEFAULT 'catalogue',
			package_path TEXT,
			package_version TEXT,
			checksum TEXT,
			license_id TEXT REFERENCES licenses(id)
		);
	`)
	if err != nil {
		preexisting.Close()
		t.Fatalf("create desktop library registry tables: %v", err)
	}
	if err := preexisting.Close(); err != nil {
		t.Fatalf("close desktop library database: %v", err)
	}

	database, err := Open(path)
	if err != nil {
		t.Fatalf("Open() should complete the existing registry schema: %v", err)
	}
	defer database.Close()

	var tableCount int
	if err := database.QueryRowContext(context.Background(), `
		SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'presentations'
	`).Scan(&tableCount); err != nil {
		t.Fatalf("check completed schema: %v", err)
	}
	if tableCount != 1 {
		t.Fatalf("presentations table count = %d, want 1", tableCount)
	}
}

func TestOpenRejectsEmptyPath(t *testing.T) {
	if _, err := Open("  "); err == nil {
		t.Fatal("Open() error = nil, want missing path error")
	}
}

func TestOpenEnforcesForeignKeys(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), "biblestage.sqlite"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer database.Close()

	_, err = database.ExecContext(context.Background(), `
		INSERT INTO translations (id, name, language, provider, license_id)
		VALUES ('test', 'Test Bible', 'en', 'local', 'missing-license')
	`)
	if err == nil {
		t.Fatal("insert with missing license succeeded, want foreign key error")
	}
}

func TestOpenRejectsNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "biblestage.sqlite")
	database, err := Open(path)
	if err != nil {
		t.Fatalf("initial Open() error = %v", err)
	}
	if _, err := database.ExecContext(context.Background(), `
		INSERT INTO schema_migrations (version) VALUES (999)
	`); err != nil {
		t.Fatalf("insert future schema version: %v", err)
	}
	if err := database.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	reopened, err := Open(path)
	if reopened != nil {
		reopened.Close()
		t.Fatal("Open() database = non-nil, want nil for newer schema")
	}
	if err == nil || !strings.Contains(err.Error(), "newer than supported") {
		t.Fatalf("Open() error = %v, want unsupported schema error", err)
	}
}
