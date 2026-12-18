package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type locationSummaryView struct {
	LocationLabel *string `json:"location_label"`
	MaterialUUID  *string `json:"material_uuid"`
	InstanceCount int     `json:"instance_count"`
	BalanceGrams  float64 `json:"balance_grams"`
}

func addLocationSummaryRoutes(mux *http.ServeMux, store *sqliteInventory) {
	mux.HandleFunc("GET /api/v1/inventory/summary", func(w http.ResponseWriter, r *http.Request) {
		writeJSON := func(code int, value any) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(value)
		}
		limit, offset := 25, 0
		if raw := r.URL.Query().Get("limit"); raw != "" {
			value, err := strconv.Atoi(raw)
			if err != nil || value < 1 || value > 100 {
				writeJSON(http.StatusBadRequest, map[string]string{"error": "invalid_limit"})
				return
			}
			limit = value
		}
		if raw := r.URL.Query().Get("offset"); raw != "" {
			value, err := strconv.Atoi(raw)
			if err != nil || value < 0 || value > 100000000 {
				writeJSON(http.StatusBadRequest, map[string]string{"error": "invalid_offset"})
				return
			}
			offset = value
		}
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		location := strings.TrimSpace(r.URL.Query().Get("location"))
		if len(q) > 200 || len(location) > 200 {
			writeJSON(http.StatusBadRequest, map[string]string{"error": "filter_too_long"})
			return
		}
		for key, values := range r.URL.Query() {
			if (key != "limit" && key != "offset" && key != "q" && key != "location") || len(values) != 1 {
				writeJSON(http.StatusBadRequest, map[string]string{"error": "invalid_inventory_parameter"})
				return
			}
		}
		qPattern, locationPattern := "", ""
		if q != "" {
			qPattern = "%" + escapeLike(q) + "%"
		}
		if location != "" {
			locationPattern = "%" + escapeLike(location) + "%"
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		const grouped = `WITH per_instance AS (
				SELECT i.instance_uuid,i.material_uuid,NULLIF(TRIM(m.location_label),'') AS location_label,
					COALESCE(SUM(mv.delta_grams),0) AS balance_grams
				FROM material_instances i
				LEFT JOIN instance_metadata m ON m.instance_uuid=i.instance_uuid
				LEFT JOIN inventory_movements mv ON mv.instance_uuid=i.instance_uuid
				WHERE (?='' OR
					LOWER(i.instance_uuid) LIKE LOWER(?) ESCAPE '\' OR
					LOWER(COALESCE(i.material_uuid,'')) LIKE LOWER(?) ESCAPE '\' OR
					LOWER(COALESCE(m.alias,'')) LIKE LOWER(?) ESCAPE '\' OR
					LOWER(COALESCE(m.location_label,'')) LIKE LOWER(?) ESCAPE '\')
					AND (?='' OR LOWER(COALESCE(m.location_label,'')) LIKE LOWER(?) ESCAPE '\')
				GROUP BY i.instance_uuid,i.material_uuid,m.location_label
			), grouped AS (
				SELECT location_label,material_uuid,COUNT(*) AS instance_count,SUM(balance_grams) AS balance_grams
				FROM per_instance
				GROUP BY location_label,material_uuid
			)`
		var total int
		args := []any{q, qPattern, qPattern, qPattern, qPattern, location, locationPattern}
		if err := store.db.QueryRowContext(ctx, grouped+" SELECT COUNT(*) FROM grouped", args...).Scan(&total); err != nil {
			writeJSON(http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		rows, err := store.db.QueryContext(ctx, grouped+` SELECT location_label,material_uuid,instance_count,balance_grams
			FROM grouped
			ORDER BY COALESCE(location_label,'') COLLATE NOCASE,COALESCE(material_uuid,'')
			LIMIT ? OFFSET ?`, append(args, limit, offset)...)
		if err != nil {
			writeJSON(http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		defer rows.Close()
		items := make([]locationSummaryView, 0)
		for rows.Next() {
			var item locationSummaryView
			var location, material sql.NullString
			if err := rows.Scan(&location, &material, &item.InstanceCount, &item.BalanceGrams); err != nil {
				writeJSON(http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
				return
			}
			if location.Valid {
				item.LocationLabel = &location.String
			}
			if material.Valid {
				item.MaterialUUID = &material.String
			}
			items = append(items, item)
		}
		if rows.Err() != nil {
			writeJSON(http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		writeJSON(http.StatusOK, map[string]any{"total": total, "limit": limit, "offset": offset, "items": items})
	})
}
