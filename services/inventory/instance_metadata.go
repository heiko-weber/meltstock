package main

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

type instanceMetadataView struct {
	InstanceUUID  string  `json:"instance_uuid"`
	Alias         *string `json:"alias"`
	LocationLabel *string `json:"location_label"`
	UpdatedAt     string  `json:"updated_at"`
}

func addInstanceMetadataRoutes(mux *http.ServeMux, store *sqliteInventory) {
	mux.HandleFunc("PUT /api/v1/instances/{uuid}/metadata", func(w http.ResponseWriter, r *http.Request) {
		writeJSON := func(code int, value any) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(value)
		}
		uuid := strings.ToLower(r.PathValue("uuid"))
		if !officialInventoryUUID(uuid) {
			http.NotFound(w, r)
			return
		}
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			writeJSON(http.StatusUnsupportedMediaType, map[string]string{"error": "content_type_must_be_application_json"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var input struct {
			Alias         *string `json:"alias"`
			LocationLabel *string `json:"location_label"`
		}
		if err := decoder.Decode(&input); err != nil {
			writeJSON(http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		var trailing any
		if err := decoder.Decode(&trailing); err != io.EOF {
			writeJSON(http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		if input.Alias == nil || input.LocationLabel == nil {
			writeJSON(http.StatusBadRequest, map[string]string{"error": "alias_and_location_required"})
			return
		}
		alias := strings.TrimSpace(*input.Alias)
		location := strings.TrimSpace(*input.LocationLabel)
		if utf8.RuneCountInString(alias) > 120 || utf8.RuneCountInString(location) > 120 {
			writeJSON(http.StatusBadRequest, map[string]string{"error": "metadata_field_too_long"})
			return
		}
		var aliasValue, locationValue *string
		if alias != "" {
			aliasValue = &alias
		}
		if location != "" {
			locationValue = &location
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		tx, err := store.db.BeginTx(ctx, nil)
		if err != nil {
			writeJSON(http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		defer tx.Rollback()
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM material_instances WHERE instance_uuid=?", uuid).Scan(&exists); err != nil {
			writeJSON(http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		if exists == 0 {
			writeJSON(http.StatusNotFound, map[string]string{"error": "instance_not_found"})
			return
		}
		updatedAt := time.Now().UTC().Format(time.RFC3339Nano)
		if _, err := tx.ExecContext(ctx, `INSERT INTO instance_metadata(instance_uuid,alias,location_label,updated_at)
			VALUES(?,?,?,?)
			ON CONFLICT(instance_uuid) DO UPDATE SET alias=excluded.alias,location_label=excluded.location_label,updated_at=excluded.updated_at`,
			uuid, aliasValue, locationValue, updatedAt); err != nil {
			writeJSON(http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		if err := tx.Commit(); err != nil {
			writeJSON(http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		writeJSON(http.StatusOK, instanceMetadataView{
			InstanceUUID: uuid, Alias: aliasValue, LocationLabel: locationValue, UpdatedAt: updatedAt,
		})
	})
}
