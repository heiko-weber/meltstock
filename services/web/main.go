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
		jsonReply(w, http.StatusOK, map[string]any{"service": "meltstock-web", "dependencies": statuses, "nfc": "web-nfc-read-only"})
	})
	addI18nRoutes(mux)
	addMaterialsPage(mux, materials)
	addMaterialDetailsProxy(mux, materials)
	addInventoryPage(mux, inventory)
	addHomePage(mux)
	server := &http.Server{Addr: getenv("WEB_ADDR", ":8080"), Handler: mux, ReadHeaderTimeout: 5 * time.Second}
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
