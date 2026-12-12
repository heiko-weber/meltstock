package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMaterialsPageAndProxy(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/materials/search" || r.URL.Query().Get("q") != "PLA" {
			http.Error(w, "unexpected query", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"total": 1, "items": []any{}})
	}))
	defer backend.Close()
	mux := http.NewServeMux()
	addMaterialsPage(mux, backend.URL)
	page := httptest.NewRecorder()
	mux.ServeHTTP(page, httptest.NewRequest("GET", "/materials", nil))
	if page.Code != 200 || !strings.Contains(page.Body.String(), "Materialien entdecken") {
		t.Fatalf("page failed: %d", page.Code)
	}
	api := httptest.NewRecorder()
	mux.ServeHTTP(api, httptest.NewRequest("GET", "/api/materials/search?q=PLA", nil))
	if api.Code != 200 || !strings.Contains(api.Body.String(), "\"total\":1") {
		t.Fatalf("proxy failed: %d %s", api.Code, api.Body.String())
	}
	invalid := httptest.NewRecorder()
	mux.ServeHTTP(invalid, httptest.NewRequest("GET", "/api/materials/search?unexpected=1", nil))
	if invalid.Code != 400 {
		t.Fatalf("expected 400, got %d", invalid.Code)
	}
}
