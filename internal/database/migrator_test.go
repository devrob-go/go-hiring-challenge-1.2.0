package database

import (
	"os"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestMigrator_UpAppliesAllUpMigrations(t *testing.T) {
	t.Parallel()

	migrationsDir := t.TempDir()
	writeMigrationFile(t, migrationsDir, "20260220120000_create_goose_test_items.sql", `
-- +goose Up
-- +goose StatementBegin
CREATE TABLE goose_test_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS goose_test_items;
-- +goose StatementEnd
`)

	writeMigrationFile(t, migrationsDir, "20260220120100_insert_goose_test_items.sql", `
-- +goose Up
-- +goose StatementBegin
INSERT INTO goose_test_items (name) VALUES ('item-1'), ('item-2');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM goose_test_items WHERE name IN ('item-1', 'item-2');
-- +goose StatementEnd
`)

	gdb, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "migrator.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatalf("failed to get sql db: %v", err)
	}
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	migrator := NewMigratorWithSQLDB(sqlDB, migrationsDir)
	if err := migrator.SetDialect("sqlite3"); err != nil {
		t.Fatalf("failed to set dialect: %v", err)
	}

	if err := migrator.Up(); err != nil {
		t.Fatalf("expected migrations up to succeed, got: %v", err)
	}

	var count int
	if err := sqlDB.QueryRow("SELECT COUNT(*) FROM goose_test_items").Scan(&count); err != nil {
		t.Fatalf("failed to count rows: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 rows after migrations, got: %d", count)
	}
}

func writeMigrationFile(t *testing.T, dir, name, content string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write migration file %s: %v", name, err)
	}
}
