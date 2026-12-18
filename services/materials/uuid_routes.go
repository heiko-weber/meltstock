package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var officialUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

type indexedEntry struct {
	Entity string `json:"entity"`
	UUID   string `json:"uuid"`
	Path   string `json:"path"`
	Reason string `json:"reason,omitempty"`
}
type indexedConflict struct {
	Entity string   `json:"entity"`
	UUID   string   `json:"uuid"`
	Paths  []string `json:"paths"`
}
type filteredIndex struct {
	Format    string            `json:"format"`
	Active    []indexedEntry    `json:"active"`
	Excluded  []indexedEntry    `json:"excluded"`
	Conflicts []indexedConflict `json:"conflicts"`
	Counts    map[string]int    `json:"counts"`
}

func loadFilteredIndex(path string) (filteredIndex, error) {
	var idx filteredIndex
	data, err := os.ReadFile(path)
	if err != nil {
		return idx, err
	}
	if err = json.Unmarshal(data, &idx); err != nil {
		return idx, err
	}
	if idx.Format != "meltstock-catalog-index-v1" || idx.Active == nil || idx.Excluded == nil || idx.Conflicts == nil {
		return idx, fmt.Errorf("invalid filtered index")
	}
	seen := map[string]bool{}
	for _, item := range idx.Active {
		if !officialUUID.MatchString(item.UUID) || !validEntityPath(item.Entity, item.Path) {
			return idx, fmt.Errorf("invalid active index entry")
		}
		key := item.Entity + ":" + strings.ToLower(item.UUID)
		if seen[key] {
			return idx, fmt.Errorf("duplicate active UUID %s", key)
		}
		seen[key] = true
	}
	for _, c := range idx.Conflicts {
		if !officialUUID.MatchString(c.UUID) || len(c.Paths) < 2 {
			return idx, fmt.Errorf("invalid conflict")
		}
		key := c.Entity + ":" + strings.ToLower(c.UUID)
		if seen[key] {
			return idx, fmt.Errorf("active UUID also conflicted: %s", key)
		}
		seen[key] = true
		for _, path := range c.Paths {
			if !validEntityPath(c.Entity, path) {
				return idx, fmt.Errorf("invalid conflict path")
			}
		}
	}
	return idx, nil
}
func validEntityPath(entity, path string) bool {
	if entity != "materials" && entity != "brands" && entity != "material-packages" {
		return false
	}
	clean := filepath.ToSlash(filepath.Clean(path))
	return !filepath.IsAbs(path) && clean == path && strings.HasPrefix(path, entity+"/") && !strings.Contains(path, "\\")
}
func addUUIDRoutes(mux *http.ServeMux, indexFile, dataRoot string) {
	send := func(w http.ResponseWriter, status int, value any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(value)
	}
	get := func(w http.ResponseWriter) (filteredIndex, bool) {
		idx, err := loadFilteredIndex(indexFile)
		if err != nil {
			send(w, 503, map[string]string{"error": "UUID index unavailable or invalid"})
			return idx, false
		}
		return idx, true
	}
	mux.HandleFunc("GET /api/v1/catalog/uuid-conflicts", func(w http.ResponseWriter, r *http.Request) {
		idx, ok := get(w)
		if !ok {
			return
		}
		send(w, 200, map[string]any{"count": len(idx.Conflicts), "items": idx.Conflicts})
	})
	mux.HandleFunc("GET /api/v1/catalog/exclusions", func(w http.ResponseWriter, r *http.Request) {
		idx, ok := get(w)
		if !ok {
			return
		}
		send(w, 200, map[string]any{"count": len(idx.Excluded), "items": idx.Excluded})
	})
	list := func(entity string, w http.ResponseWriter) {
		idx, ok := get(w)
		if !ok {
			return
		}
		items := make([]indexedEntry, 0)
		for _, e := range idx.Active {
			if e.Entity == entity {
				items = append(items, e)
			}
		}
		send(w, 200, map[string]any{"count": len(items), "items": items})
	}
	mux.HandleFunc("GET /api/v1/uuid/materials", func(w http.ResponseWriter, r *http.Request) { list("materials", w) })
	mux.HandleFunc("GET /api/v1/brands", func(w http.ResponseWriter, r *http.Request) { list("brands", w) })
	mux.HandleFunc("GET /api/v1/uuid/material-packages", func(w http.ResponseWriter, r *http.Request) { list("material-packages", w) })
	read := func(entity, id string, w http.ResponseWriter, r *http.Request) {
		if !officialUUID.MatchString(id) {
			http.NotFound(w, r)
			return
		}
		idx, ok := get(w)
		if !ok {
			return
		}
		for _, c := range idx.Conflicts {
			if c.Entity == entity && strings.EqualFold(c.UUID, id) {
				send(w, 409, map[string]any{"error": "ambiguous_uuid", "uuid": id, "sources": c.Paths})
				return
			}
		}
		for _, e := range idx.Active {
			if e.Entity != entity || !strings.EqualFold(e.UUID, id) {
				continue
			}
			if !validEntityPath(e.Entity, e.Path) {
				send(w, 500, map[string]string{"error": "unsafe index path"})
				return
			}
			file := filepath.Join(dataRoot, filepath.FromSlash(e.Path))
			data, err := os.ReadFile(file)
			if err != nil {
				send(w, 503, map[string]string{"error": "source unavailable"})
				return
			}
			w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(data)
			return
		}
		http.NotFound(w, r)
	}
	mux.HandleFunc("GET /api/v1/uuid/materials/{uuid}", func(w http.ResponseWriter, r *http.Request) { read("materials", r.PathValue("uuid"), w, r) })
	mux.HandleFunc("GET /api/v1/brands/{uuid}", func(w http.ResponseWriter, r *http.Request) { read("brands", r.PathValue("uuid"), w, r) })
	mux.HandleFunc("GET /api/v1/uuid/material-packages/{uuid}", func(w http.ResponseWriter, r *http.Request) { read("material-packages", r.PathValue("uuid"), w, r) })
}
