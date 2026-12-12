package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
)

func addBrandSuggestions(mux *http.ServeMux, service *searchService) {
	mux.HandleFunc("GET /api/v1/materials/brands", func(w http.ResponseWriter, r *http.Request) {
		idx, err := service.get()
		if err != nil {
			http.Error(w, "search index unavailable", 503)
			return
		}
		seen := map[string]bool{}
		names := []string{}
		for _, m := range idx.Items {
			if m.BrandSlug != "" && !seen[m.BrandSlug] {
				seen[m.BrandSlug] = true
				names = append(names, m.BrandSlug)
			}
		}
		sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": names, "count": len(names)})
	})
}
