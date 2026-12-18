package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestSQLiteMigrationPersists(t *testing.T) {
	dir := t.TempDir()
	s, err := openSQLiteInventory(dir)
	if err != nil {
		t.Fatal(err)
	}
	v, err := s.version(context.Background())
	if err != nil || v != 1 {
		t.Fatalf("version=%d err=%v", v, err)
	}
	if err := s.close(); err != nil {
		t.Fatal(err)
	}
	s, err = openSQLiteInventory(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	v, err = s.version(context.Background())
	if err != nil || v != 1 {
		t.Fatalf("reopen version=%d err=%v", v, err)
	}
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM material_instances").Scan(&count); err != nil || count != 0 {
		t.Fatalf("instances=%d err=%v", count, err)
	}
}
func TestSQLiteRejectsFutureVersion(t *testing.T) {
	dir := t.TempDir()
	s, err := openSQLiteInventory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("INSERT INTO schema_migrations VALUES (999,'future')"); err != nil {
		t.Fatal(err)
	}
	_ = s.close()
	if _, err := openSQLiteInventory(dir); err == nil {
		t.Fatal("future migration accepted")
	}
}
func TestSQLiteRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "inventory.sqlite")); err != nil {
		t.Fatal(err)
	}
	if _, err := openSQLiteInventory(dir); err == nil {
		t.Fatal("symlink accepted")
	}
}
func TestSQLiteForeignKeys(t *testing.T) {
	s, err := openSQLiteInventory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.close()
	_, err = s.db.Exec("INSERT INTO instance_metadata(instance_uuid,updated_at) VALUES('123e4567-e89b-42d3-a456-426614174000','now')")
	if err == nil {
		t.Fatal("foreign key constraint not enforced")
	}
	if err == sql.ErrNoRows {
		t.Fatal("unexpected no rows")
	}
}
