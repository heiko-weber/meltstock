package main

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type inventoryMovementView struct {
	MovementID        int64   `json:"movement_id"`
	InstanceUUID      string  `json:"instance_uuid"`
	DeltaGrams        float64 `json:"delta_grams"`
	Reason            string  `json:"reason"`
	OccurredAt        string  `json:"occurred_at"`
	BalanceAfterGrams float64 `json:"balance_after_grams"`
}

func addInventoryMovementRoutes(mux *http.ServeMux, store *sqliteInventory) {
	writeJSON := func(w http.ResponseWriter, code int, value any) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(value)
	}

	mux.HandleFunc("POST /api/v1/instances/{uuid}/movements", func(w http.ResponseWriter, r *http.Request) {
		uuid := strings.ToLower(r.PathValue("uuid"))
		if !officialInventoryUUID(uuid) {
			http.NotFound(w, r)
			return
		}
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "content_type_must_be_application_json"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var input struct {
			DeltaGrams *float64 `json:"delta_grams"`
			Reason     string   `json:"reason"`
		}
		if err := decoder.Decode(&input); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		var trailing any
		if err := decoder.Decode(&trailing); err != io.EOF {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		if input.DeltaGrams == nil || math.IsNaN(*input.DeltaGrams) || math.IsInf(*input.DeltaGrams, 0) || *input.DeltaGrams == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_delta_grams"})
			return
		}
		input.Reason = strings.TrimSpace(input.Reason)
		if input.Reason == "" || utf8.RuneCountInString(input.Reason) > 240 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_movement_reason"})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		tx, err := store.db.BeginTx(ctx, nil)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		defer tx.Rollback()

		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM material_instances WHERE instance_uuid=?", uuid).Scan(&exists); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		if exists == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "instance_not_found"})
			return
		}
		var balance float64
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(SUM(delta_grams),0) FROM inventory_movements WHERE instance_uuid=?", uuid).Scan(&balance); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		newBalance := balance + *input.DeltaGrams
		if math.IsInf(newBalance, 0) || math.IsNaN(newBalance) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_delta_grams"})
			return
		}
		if newBalance < 0 {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "movement_would_make_negative"})
			return
		}
		occurredAt := time.Now().UTC().Format(time.RFC3339Nano)
		result, err := tx.ExecContext(ctx, "INSERT INTO inventory_movements(instance_uuid,delta_grams,reason,occurred_at) VALUES(?,?,?,?)", uuid, *input.DeltaGrams, input.Reason, occurredAt)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		movementID, err := result.LastInsertId()
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		if err := tx.Commit(); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		writeJSON(w, http.StatusCreated, inventoryMovementView{
			MovementID: movementID, InstanceUUID: uuid, DeltaGrams: *input.DeltaGrams,
			Reason: input.Reason, OccurredAt: occurredAt, BalanceAfterGrams: newBalance,
		})
	})

	mux.HandleFunc("GET /api/v1/instances/{uuid}/movements", func(w http.ResponseWriter, r *http.Request) {
		uuid := strings.ToLower(r.PathValue("uuid"))
		if !officialInventoryUUID(uuid) {
			http.NotFound(w, r)
			return
		}
		limit, offset := 50, 0
		if raw := r.URL.Query().Get("limit"); raw != "" {
			value, err := strconv.Atoi(raw)
			if err != nil || value < 1 || value > 100 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_limit"})
				return
			}
			limit = value
		}
		if raw := r.URL.Query().Get("offset"); raw != "" {
			value, err := strconv.Atoi(raw)
			if err != nil || value < 0 || value > 100000000 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_offset"})
				return
			}
			offset = value
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		var exists, total int
		if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM material_instances WHERE instance_uuid=?", uuid).Scan(&exists); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		if exists == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "instance_not_found"})
			return
		}
		if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM inventory_movements WHERE instance_uuid=?", uuid).Scan(&total); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		var balance float64
		if err := store.db.QueryRowContext(ctx, "SELECT COALESCE(SUM(delta_grams),0) FROM inventory_movements WHERE instance_uuid=?", uuid).Scan(&balance); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		rows, err := store.db.QueryContext(ctx, `SELECT movement_id,instance_uuid,delta_grams,reason,occurred_at,balance_after_grams
			FROM (
				SELECT movement_id,instance_uuid,delta_grams,reason,occurred_at,
					SUM(delta_grams) OVER (ORDER BY occurred_at,movement_id ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS balance_after_grams
				FROM inventory_movements WHERE instance_uuid=?
			)
			ORDER BY occurred_at DESC,movement_id DESC LIMIT ? OFFSET ?`, uuid, limit, offset)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		defer rows.Close()
		items := make([]inventoryMovementView, 0)
		for rows.Next() {
			var item inventoryMovementView
			if err := rows.Scan(&item.MovementID, &item.InstanceUUID, &item.DeltaGrams, &item.Reason, &item.OccurredAt, &item.BalanceAfterGrams); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
				return
			}
			items = append(items, item)
		}
		if rows.Err() != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"instance_uuid": uuid, "total": total, "limit": limit, "offset": offset,
			"balance_grams": balance, "items": items,
		})
	})
}
