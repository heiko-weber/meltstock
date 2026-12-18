package main

import (
	"embed"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

//go:embed static/inventory.html static/inventory.js static/nfc.js
var inventoryPage embed.FS
var inventoryUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

func addInventoryPage(mux *http.ServeMux, inventoryBase string) {
	client := &http.Client{Timeout: 8 * time.Second}
	mux.HandleFunc("GET /inventory", func(w http.ResponseWriter, r *http.Request) {
		data, err := inventoryPage.ReadFile("static/inventory.html")
		if err != nil {
			http.Error(w, "page unavailable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	})
	mux.HandleFunc("GET /inventory.js", func(w http.ResponseWriter, r *http.Request) {
		data, err := inventoryPage.ReadFile("static/inventory.js")
		if err != nil {
			http.Error(w, "script unavailable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	})
	mux.HandleFunc("GET /nfc.js", func(w http.ResponseWriter, r *http.Request) {
		data, err := inventoryPage.ReadFile("static/nfc.js")
		if err != nil {
			http.Error(w, "script unavailable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	})
	proxy := func(w http.ResponseWriter, r *http.Request, target string, query url.Values) {
		var body io.Reader
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			body = r.Body
		}
		endpoint := strings.TrimRight(inventoryBase, "/") + target
		if len(query) > 0 {
			endpoint += "?" + query.Encode()
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, endpoint, body)
		if err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			req.Header.Set("Content-Type", r.Header.Get("Content-Type"))
		}
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, "inventory service unavailable", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, io.LimitReader(resp.Body, 2<<20))
	}
	mux.HandleFunc("GET /api/inventory/instances", func(w http.ResponseWriter, r *http.Request) {
		allowed := map[string]bool{"limit": true, "offset": true, "q": true, "location": true}
		query := url.Values{}
		for key, values := range r.URL.Query() {
			if !allowed[key] || len(values) != 1 {
				http.Error(w, "invalid inventory parameter", http.StatusBadRequest)
				return
			}
			if key == "limit" || key == "offset" {
				value, err := strconv.Atoi(values[0])
				if err != nil || (key == "limit" && (value < 1 || value > 100)) || (key == "offset" && (value < 0 || value > 100000000)) {
					http.Error(w, "invalid inventory parameter", http.StatusBadRequest)
					return
				}
			} else if len(values[0]) > 200 {
				http.Error(w, "invalid inventory parameter", http.StatusBadRequest)
				return
			}
			query.Set(key, values[0])
		}
		proxy(w, r, "/api/v1/instances", query)
	})
	mux.HandleFunc("GET /api/inventory/summary", func(w http.ResponseWriter, r *http.Request) {
		query, ok := inventorySummaryQuery(w, r)
		if !ok {
			return
		}
		proxy(w, r, "/api/v1/inventory/summary", query)
	})
	mux.HandleFunc("POST /api/inventory/instances", func(w http.ResponseWriter, r *http.Request) {
		proxy(w, r, "/api/v1/instances", nil)
	})
	mux.HandleFunc("GET /api/inventory/instances/{uuid}", func(w http.ResponseWriter, r *http.Request) {
		uuid := r.PathValue("uuid")
		if !inventoryUUID.MatchString(uuid) {
			http.NotFound(w, r)
			return
		}
		proxy(w, r, "/api/v1/instances/"+strings.ToLower(uuid), nil)
	})
	mux.HandleFunc("GET /api/inventory/instances/{uuid}/movements", func(w http.ResponseWriter, r *http.Request) {
		uuid := r.PathValue("uuid")
		if !inventoryUUID.MatchString(uuid) {
			http.NotFound(w, r)
			return
		}
		query, ok := movementQuery(w, r)
		if !ok {
			return
		}
		proxy(w, r, "/api/v1/instances/"+strings.ToLower(uuid)+"/movements", query)
	})
	mux.HandleFunc("POST /api/inventory/instances/{uuid}/movements", func(w http.ResponseWriter, r *http.Request) {
		uuid := r.PathValue("uuid")
		if !inventoryUUID.MatchString(uuid) {
			http.NotFound(w, r)
			return
		}
		proxy(w, r, "/api/v1/instances/"+strings.ToLower(uuid)+"/movements", nil)
	})
	mux.HandleFunc("PUT /api/inventory/instances/{uuid}/metadata", func(w http.ResponseWriter, r *http.Request) {
		uuid := r.PathValue("uuid")
		if !inventoryUUID.MatchString(uuid) {
			http.NotFound(w, r)
			return
		}
		proxy(w, r, "/api/v1/instances/"+strings.ToLower(uuid)+"/metadata", nil)
	})
}

func inventorySummaryQuery(w http.ResponseWriter, r *http.Request) (url.Values, bool) {
	allowed := map[string]bool{"limit": true, "offset": true, "location": true, "q": true}
	query := url.Values{}
	for key, values := range r.URL.Query() {
		if !allowed[key] || len(values) != 1 {
			http.Error(w, "invalid inventory parameter", http.StatusBadRequest)
			return nil, false
		}
		if key == "limit" || key == "offset" {
			value, err := strconv.Atoi(values[0])
			if err != nil || (key == "limit" && (value < 1 || value > 100)) || (key == "offset" && (value < 0 || value > 100000000)) {
				http.Error(w, "invalid inventory parameter", http.StatusBadRequest)
				return nil, false
			}
		} else if len(values[0]) > 200 {
			http.Error(w, "invalid inventory parameter", http.StatusBadRequest)
			return nil, false
		}
		query.Set(key, values[0])
	}
	return query, true
}

func movementQuery(w http.ResponseWriter, r *http.Request) (url.Values, bool) {
	allowed := map[string]bool{"limit": true, "offset": true}
	query := url.Values{}
	for key, values := range r.URL.Query() {
		if !allowed[key] || len(values) != 1 {
			http.Error(w, "invalid movement parameter", http.StatusBadRequest)
			return nil, false
		}
		value, err := strconv.Atoi(values[0])
		if err != nil || (key == "limit" && (value < 1 || value > 100)) || (key == "offset" && (value < 0 || value > 100000000)) {
			http.Error(w, "invalid movement parameter", http.StatusBadRequest)
			return nil, false
		}
		query.Set(key, values[0])
	}
	return query, true
}
