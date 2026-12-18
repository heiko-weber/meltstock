package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

func inventoryRouter(store *inventoryStore, sqliteStore *sqliteInventory, validateCatalogUUID catalogUUIDValidator) http.Handler {
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, code int, value any) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(value)
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]string{"service": "meltstock-inventory", "status": "ok"})
	})
	mux.HandleFunc("GET /api/v1/info", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]string{"service": "meltstock-inventory", "stage": "web-3a2d-validated-instance-registration", "data_model": "OpenPrintTag specification"})
	})
	mux.HandleFunc("GET /api/v1/storage/status", func(w http.ResponseWriter, r *http.Request) {
		var instances int
		if err := sqliteStore.db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM material_instances").Scan(&instances); err != nil {
			reply(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		reply(w, http.StatusOK, map[string]any{"service": "meltstock-inventory", "storage": store.statusSnapshot(), "instances": instances, "read_only": false})
	})
	addInstanceReadRoutes(mux, sqliteStore, validateCatalogUUID)
	return mux
}

func main() {
	dir := os.Getenv("INVENTORY_DATA_DIR")
	if dir == "" {
		dir = "/data"
	}
	store, err := openInventoryStore(dir)
	if err != nil {
		log.Fatal(err)
	}
	sqliteStore, err := openSQLiteInventory(dir)
	if err != nil {
		log.Fatal(err)
	}
	defer sqliteStore.close()
	materialsURL := os.Getenv("MATERIALS_URL")
	if materialsURL == "" {
		materialsURL = "http://materials:8081"
	}
	validator := catalogUUIDValidatorFor(&http.Client{Timeout: 3 * time.Second}, materialsURL)
	log.Fatal((&http.Server{Addr: ":8082", Handler: inventoryRouter(store, sqliteStore, validator), ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}
