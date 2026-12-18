package main

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed migrations/001_inventory.sql
var inventoryMigrations embed.FS

const inventoryMigrationVersion = 1

type sqliteInventory struct{ db *sql.DB }

func openSQLiteInventory(dir string) (*sqliteInventory, error) {
	if dir == "" {
		return nil, errors.New("empty inventory data directory")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "inventory.sqlite")
	// Refuse symlinks and do not overwrite any existing database.
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("database path is not a regular file: %s", path)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	fail := func(err error) (*sqliteInventory, error) { _ = db.Close(); return nil, err }
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	for _, stmt := range []string{"PRAGMA busy_timeout=5000", "PRAGMA foreign_keys=ON"} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fail(err)
		}
	}
	if err := db.PingContext(ctx); err != nil {
		return fail(err)
	}
	if err := migrateInventory(ctx, db); err != nil {
		return fail(err)
	}
	return &sqliteInventory{db: db}, nil
}
func migrateInventory(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)"); err != nil {
		return err
	}
	var version int
	if err = tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&version); err != nil {
		return err
	}
	if version > inventoryMigrationVersion {
		return fmt.Errorf("unsupported future inventory schema version: %d", version)
	}
	if version == 0 {
		migration, err := inventoryMigrations.ReadFile("migrations/001_inventory.sql")
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, string(migration)); err != nil {
			return fmt.Errorf("migration 001: %w", err)
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations(version,applied_at) VALUES(?,?)", inventoryMigrationVersion, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (s *sqliteInventory) version(ctx context.Context) (int, error) {
	var v int
	err := s.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&v)
	return v, err
}
func (s *sqliteInventory) close() error { return s.db.Close() }
