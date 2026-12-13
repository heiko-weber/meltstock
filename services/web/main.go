package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	materials := getenv("MATERIALS_URL", "http://materials:8081")
	inventory := getenv("INVENTORY_URL", "http://inventory:8082")
	client := &http.Client{Timeout: 2 * time.Second}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		jsonReply(w, http.StatusOK, map[string]string{"service": "meltstock-web", "status": "ok"})
	})
	mux.HandleFunc("GET /api/v1/status", func(w http.ResponseWriter, r *http.Request) {
		statuses := map[string]string{}
		for name, base := range map[string]string{"materials": materials, "inventory": inventory} {
			resp, err := client.Get(base + "/healthz")
			if err != nil {
				statuses[name] = "unreachable"
				continue
			}
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				statuses[name] = "ok"
			} else {
				statuses[name] = "unhealthy"
			}
		}
		jsonReply(w, http.StatusOK, map[string]any{"service": "meltstock-web", "dependencies": statuses, "nfc": "disabled-in-web1"})
	})
	addI18nRoutes(mux)
	addMaterialsPage(mux, materials)
	addMaterialDetailsProxy(mux, materials)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!doctype html><html lang="de"><meta name="viewport" content="width=device-width,initial-scale=1"><title>meltstock</title><style>body{font:16px system-ui;margin:0;background:#f5f7fa;color:#172334}header{background:#133c5c;color:white;padding:24px}main{max-width:900px;margin:24px auto;padding:16px}.card{background:white;border-radius:12px;padding:24px;box-shadow:0 2px 10px #0001}a{color:#006da8}code{overflow-wrap:anywhere}</style><header><h1>meltstock</h1><p>OpenPrintTag material and inventory platform</p></header><main><section class="card"><h2>WEB-1 foundation</h2><p>Three independent Go services. Material catalog, inventory, and NFC write functions are not yet implemented.</p><p><a href="/api/v1/status">Service status (JSON)</a></p><p>NFC writing is disabled.</p></section></main></html>`))
	})
	server := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
func jsonReply(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}
