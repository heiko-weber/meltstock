package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"
)

type detailRecord struct {
	Source   string          `json:"source"`
	Material json.RawMessage `json:"material"`
}
type detailIndex struct {
	Format  string                  `json:"format"`
	Count   int                     `json:"count"`
	Records map[string]detailRecord `json:"records"`
}

func addMaterialDetails(mux *http.ServeMux, path string) {
	var once sync.Once
	var idx detailIndex
	var loadErr error
	mux.HandleFunc("GET /api/v1/materials/details/{uuid}", func(w http.ResponseWriter, r *http.Request) {
		uid := strings.ToLower(r.PathValue("uuid"))
		if !officialUUID.MatchString(uid) {
			http.NotFound(w, r)
			return
		}
		once.Do(func() {
			raw, err := os.ReadFile(path)
			if err != nil {
				loadErr = err
				return
			}
			loadErr = json.Unmarshal(raw, &idx)
			if loadErr == nil && (idx.Format != "meltstock-material-details-v1" || idx.Count != len(idx.Records)) {
				loadErr = os.ErrInvalid
			}
		})
		if loadErr != nil {
			http.Error(w, "details unavailable", 503)
			return
		}
		record, ok := idx.Records[uid]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(record)
	})
}
