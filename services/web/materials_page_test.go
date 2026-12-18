package main

import (
	"encoding/json"
	"io"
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

func TestPrimaryNavigationOrderIsConsistentAcrossPages(t *testing.T) {
	pages := []struct {
		name string
		fs   interface {
			ReadFile(string) ([]byte, error)
		}
		path string
	}{
		{name: "overview", fs: homePage, path: "static/index.html"},
		{name: "materials", fs: materialsPage, path: "static/materials.html"},
		{name: "inventory", fs: inventoryPage, path: "static/inventory.html"},
	}
	want := []string{`href="/"`, `href="/materials"`, `href="/inventory"`}
	for _, page := range pages {
		t.Run(page.name, func(t *testing.T) {
			data, err := page.fs.ReadFile(page.path)
			if err != nil {
				t.Fatal(err)
			}
			html := string(data)
			start := strings.Index(html, "<nav")
			if start < 0 {
				t.Fatal("navigation not found")
			}
			end := strings.Index(html[start:], "</nav>")
			if end < 0 {
				t.Fatal("navigation is not closed")
			}
			nav := html[start : start+end]
			last := -1
			for _, href := range want {
				index := strings.Index(nav, href)
				if index <= last {
					t.Errorf("navigation links are missing or out of order: %s", href)
				}
				last = index
			}
		})
	}
}

func TestMaterialsProxyForwardsBoundedUUIDFilters(t *testing.T) {
	const uuid1 = "123e4567-e89b-42d3-a456-426614174000"
	const uuid2 = "123e4567-e89b-42d3-a456-426614174001"
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.URL.Query()["uuid"]
		if r.URL.Path != "/api/v1/materials/search" || len(got) != 2 || got[0] != uuid1 || got[1] != uuid2 {
			t.Errorf("UUID filters not forwarded: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"total":0,"items":[]}`)
	}))
	defer backend.Close()
	mux := http.NewServeMux()
	addMaterialsPage(mux, backend.URL)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/materials/search?uuid="+uuid1+"&uuid="+uuid2, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("UUID filter proxy status=%d body=%s", w.Code, w.Body.String())
	}
	for _, path := range []string{"/api/materials/search?uuid=invalid", "/api/materials/search?uuid="} {
		w = httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", path, w.Code)
		}
	}
}
