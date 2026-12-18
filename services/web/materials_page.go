package main

import (
	"context"
	"embed"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

//go:embed static/materials.html
var materialsPage embed.FS

func addMaterialsPage(mux *http.ServeMux, materialsBase string) {
	client := &http.Client{Timeout: 8 * time.Second}
	mux.HandleFunc("GET /materials", func(w http.ResponseWriter, r *http.Request) {
		data, err := materialsPage.ReadFile("static/materials.html")
		if err != nil {
			http.Error(w, "page unavailable", 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	})
	proxy := func(w http.ResponseWriter, r *http.Request, target string, query url.Values) {
		base, err := url.Parse(strings.TrimRight(materialsBase, "/") + target)
		if err != nil {
			http.Error(w, "backend unavailable", 503)
			return
		}
		base.RawQuery = query.Encode()
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.String(), nil)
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
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, io.LimitReader(resp.Body, 2<<20))
	}
	mux.HandleFunc("GET /api/materials/brands", func(w http.ResponseWriter, r *http.Request) { proxy(w, r, "/api/v1/materials/brands", url.Values{}) })
	mux.HandleFunc("GET /api/materials/search", func(w http.ResponseWriter, r *http.Request) {
		allowed := map[string]bool{"q": true, "brand": true, "brand_contains": true, "class": true, "type": true, "tag": true, "color": true, "limit": true, "offset": true, "uuid": true}
		query := url.Values{}
		for key, vals := range r.URL.Query() {
			if key == "uuid" {
				if len(vals) < 1 || len(vals) > 100 {
					http.Error(w, "invalid UUID filter", 400)
					return
				}
				for _, uuid := range vals {
					if !inventoryUUID.MatchString(uuid) {
						http.Error(w, "invalid UUID filter", 400)
						return
					}
					query.Add(key, uuid)
				}
				continue
			}
			if !allowed[key] || len(vals) != 1 || len(vals[0]) > 200 {
				http.Error(w, "invalid search parameter", 400)
				return
			}
			query.Set(key, vals[0])
		}
		proxy(w, r, "/api/v1/materials/search", query)
	})
}
