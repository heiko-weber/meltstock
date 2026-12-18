package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

type searchService struct {
	mu    sync.RWMutex
	index *searchIndex
	path  string
}

func newSearchService(path string) *searchService { return &searchService{path: path} }
func (s *searchService) get() (*searchIndex, error) {
	s.mu.RLock()
	idx := s.index
	s.mu.RUnlock()
	if idx != nil {
		return idx, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.index != nil {
		return s.index, nil
	}
	loaded, err := loadSearchIndex(s.path)
	if err != nil {
		return nil, err
	}
	s.index = loaded
	return loaded, nil
}
func parsePage(raw string, fallback, max int) (int, bool) {
	if raw == "" {
		return fallback, true
	}
	v, err := strconv.Atoi(raw)
	return v, err == nil && v >= 0 && v <= max
}
func matchesMaterial(m searchMaterial, q, brand, class, typ, tag, color string) bool {
	norm := func(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
	if q != "" && !strings.Contains(norm(m.Name+" "+m.Slug+" "+m.BrandSlug), q) {
		return false
	}
	if brand != "" && norm(m.BrandSlug) != brand {
		return false
	}
	if class != "" && norm(m.MaterialClass) != class {
		return false
	}
	if typ != "" && norm(m.MaterialType) != typ {
		return false
	}
	if color != "" && norm(m.ColorRGBA) != color {
		return false
	}
	if tag != "" {
		found := false
		for _, t := range m.Tags {
			if norm(t) == tag {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
func addSearchRoutes(mux *http.ServeMux, indexPath string) {
	service := newSearchService(indexPath)
	addBrandSuggestions(mux, service)
	mux.HandleFunc("GET /api/v1/materials/search", func(w http.ResponseWriter, r *http.Request) {
		values := r.URL.Query()
		limit, ok := parsePage(values.Get("limit"), 25, 100)
		if !ok || limit < 1 {
			http.Error(w, "limit must be between 1 and 100", 400)
			return
		}
		offset, ok := parsePage(values.Get("offset"), 0, 100000000)
		if !ok {
			http.Error(w, "offset must be a nonnegative integer", 400)
			return
		}
		norm := func(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
		q, brand, class, typ, tag, color := norm(values.Get("q")), norm(values.Get("brand")), norm(values.Get("class")), norm(values.Get("type")), norm(values.Get("tag")), norm(values.Get("color"))
		brandContains := norm(values.Get("brand_contains"))
		if len(q) > 200 || len(brand) > 100 || len(class) > 100 || len(typ) > 100 || len(tag) > 100 || len(color) > 100 || len(brandContains) > 100 {
			http.Error(w, "filter too long", 400)
			return
		}
		uuidFilters := values["uuid"]
		if len(uuidFilters) > 100 {
			http.Error(w, "too many UUID filters", 400)
			return
		}
		uuidSet := make(map[string]bool, len(uuidFilters))
		for _, uuid := range uuidFilters {
			uuid = strings.ToLower(strings.TrimSpace(uuid))
			if !officialUUID.MatchString(uuid) {
				http.Error(w, "invalid UUID filter", 400)
				return
			}
			uuidSet[uuid] = true
		}
		idx, err := service.get()
		if err != nil {
			http.Error(w, "search index unavailable", 503)
			return
		}
		results := make([]searchMaterial, 0, limit)
		total := 0
		for _, m := range idx.Items {
			if len(uuidSet) != 0 && !uuidSet[strings.ToLower(m.UUID)] {
				continue
			}
			if !matchesMaterial(m, q, brand, class, typ, tag, color) {
				continue
			}
			if brandContains != "" && !strings.Contains(norm(m.BrandSlug), brandContains) {
				continue
			}
			if total >= offset && len(results) < limit {
				results = append(results, m)
			}
			total++
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]any{"total": total, "limit": limit, "offset": offset, "items": results, "catalog_commit": idx.DatabaseGitCommit})
	})
}
func searchIndexPath() string { return os.Getenv("MATERIALS_SEARCH_INDEX") }
