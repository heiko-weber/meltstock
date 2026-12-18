package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUUIDRoutesConflictAndExclusion(t *testing.T) {
	dir := t.TempDir()
	uid := "f8440111-55c0-55b7-8009-f70292f1bfbf"
	packageUUID := "f8440111-55c0-55b7-8009-f70292f1bfc0"
	path := filepath.Join(dir, "index.json")
	index := filteredIndex{Format: "meltstock-catalog-index-v1", Active: []indexedEntry{
		{Entity: "materials", UUID: uid, Path: "materials/fiberlogy/good.yaml"},
		{Entity: "material-packages", UUID: packageUUID, Path: "material-packages/fiberlogy/package.yaml"},
	}, Excluded: []indexedEntry{{Entity: "materials", UUID: uid, Path: "materials/fiberlogy/bad.yaml", Reason: "test"}}, Conflicts: []indexedConflict{}, Counts: map[string]int{"active": 2, "excluded": 1, "conflicts": 0}}
	data, _ := json.Marshal(index)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(dir, "materials", "fiberlogy")
	if err := os.MkdirAll(folder, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "good.yaml"), []byte("name: good\n"), 0600); err != nil {
		t.Fatal(err)
	}
	packages := filepath.Join(dir, "material-packages", "fiberlogy")
	if err := os.MkdirAll(packages, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packages, "package.yaml"), []byte("uuid: "+packageUUID+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	addUUIDRoutes(mux, path, dir)
	request := func(url string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		return w
	}
	if w := request("/api/v1/uuid/materials/" + uid); w.Code != 200 || w.Body.String() != "name: good\n" {
		t.Fatalf("lookup %d %s", w.Code, w.Body.String())
	}
	if w := request("/api/v1/uuid/material-packages/" + packageUUID); w.Code != 200 || w.Body.String() != "uuid: "+packageUUID+"\n" {
		t.Fatalf("package lookup %d %s", w.Code, w.Body.String())
	}
	if w := request("/api/v1/catalog/exclusions"); w.Code != 200 {
		t.Fatalf("exclusions %d", w.Code)
	}
	index.Active = []indexedEntry{}
	index.Conflicts = []indexedConflict{{Entity: "materials", UUID: uid, Paths: []string{"materials/fiberlogy/good.yaml", "materials/fiberlogy/bad.yaml"}}}
	data, _ = json.Marshal(index)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if w := request("/api/v1/uuid/materials/" + uid); w.Code != 409 {
		t.Fatalf("conflict expected 409, got %d", w.Code)
	}
}
