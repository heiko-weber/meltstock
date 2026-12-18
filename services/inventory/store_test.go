package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestStoragePersistsAcrossReopen(t *testing.T) {
	dir := t.TempDir()
	a, err := openInventoryStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := openInventoryStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if a.status.CreatedUTC != b.status.CreatedUTC {
		t.Fatal("storage initialization not persistent")
	}
	info, err := os.Stat(filepath.Join(dir, "storage.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("metadata permissions: %v", info.Mode())
	}
}
func TestStorageRejectsCorruptData(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "storage.json"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := openInventoryStore(dir); err == nil {
		t.Fatal("corrupt storage accepted")
	}
}
func TestReadOnlyStatus(t *testing.T) {
	dir := t.TempDir()

	store, err := openInventoryStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	sqliteStore, err := openSQLiteInventory(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer sqliteStore.close()

	router := inventoryRouter(store, sqliteStore, func(context.Context, string, string) error { return nil })

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/storage/status", nil))
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	var response struct {
		Instances int  `json:"instances"`
		ReadOnly  bool `json:"read_only"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Instances != 0 || response.ReadOnly {
		t.Fatalf("unexpected status: %+v", response)
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/storage/status", nil))
	if w.Code != 405 {
		t.Fatalf("write method accepted: %d", w.Code)
	}
}
