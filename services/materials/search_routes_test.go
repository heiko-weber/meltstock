package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSearchRouteFiltersAndPagination(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "search.json")
	idx := searchIndex{Format: "meltstock-material-search-v1", DatabaseGitCommit: "commit", SchemaGitCommit: "schema", Count: 3, Items: []searchMaterial{
		{UUID: "123e4567-e89b-42d3-a456-426614174000", Path: "materials/a.yaml", Name: "Galaxy PLA", BrandSlug: "alpha", MaterialClass: "FFF", MaterialType: "PLA", Tags: []string{"matte"}},
		{UUID: "123e4567-e89b-42d3-a456-426614174001", Path: "materials/b.yaml", Name: "PLA Red", BrandSlug: "alpha", MaterialClass: "FFF", MaterialType: "PLA", Tags: []string{"silk"}},
		{UUID: "123e4567-e89b-42d3-a456-426614174002", Path: "materials/c.yaml", Name: "PETG", BrandSlug: "beta", MaterialClass: "FFF", MaterialType: "PETG"},
	}}
	data, _ := json.Marshal(idx)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	addSearchRoutes(mux, path)
	check := func(url string, code, total, count int) {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		if w.Code != code {
			t.Fatalf("%s: status %d: %s", url, w.Code, w.Body.String())
		}
		if code != 200 {
			return
		}
		var result struct {
			Total int              `json:"total"`
			Items []searchMaterial `json:"items"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Total != total || len(result.Items) != count {
			t.Fatalf("%s: %+v", url, result)
		}
	}
	check("/api/v1/materials/search?q=PLA", 200, 2, 2)
	check("/api/v1/materials/search?brand=alpha&type=pla&tag=matte", 200, 1, 1)
	check("/api/v1/materials/search?uuid=123e4567-e89b-42d3-a456-426614174001&uuid=123e4567-e89b-42d3-a456-426614174002", 200, 2, 2)
	check("/api/v1/materials/search?uuid=123e4567-e89b-42d3-a456-426614174001", 200, 1, 1)
	check("/api/v1/materials/search?limit=1&offset=1", 200, 3, 1)
	check("/api/v1/materials/search?offset=999", 200, 3, 0)
	check("/api/v1/materials/search?limit=101", 400, 0, 0)
	check("/api/v1/materials/search?offset=-1", 400, 0, 0)
	check("/api/v1/materials/search?uuid=invalid", 400, 0, 0)
}
