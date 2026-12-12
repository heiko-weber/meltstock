package main

import (
	"io"
	"net/http"
	"strings"
	"time"
)

func addMaterialDetailsProxy(mux *http.ServeMux, materialsBase string) {
	client := &http.Client{Timeout: 8 * time.Second}
	mux.HandleFunc("GET /api/materials/details/{uuid}", func(w http.ResponseWriter, r *http.Request) {
		uid := r.PathValue("uuid")
		if len(uid) != 36 || strings.ContainsAny(uid, "/\\?") {
			http.NotFound(w, r)
			return
		}
		req, err := http.NewRequestWithContext(r.Context(), "GET", strings.TrimRight(materialsBase, "/")+"/api/v1/materials/details/"+uid, nil)
		if err != nil {
			http.Error(w, "invalid request", 400)
			return
		}
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, "material service unavailable", 502)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, io.LimitReader(resp.Body, 1<<20))
	})
}
