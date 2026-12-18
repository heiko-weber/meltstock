package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type instanceView struct {
	InstanceUUID  string  `json:"instance_uuid"`
	MaterialUUID  *string `json:"material_uuid"`
	PackageUUID   *string `json:"package_uuid"`
	CreatedAt     string  `json:"created_at"`
	Alias         *string `json:"alias"`
	LocationLabel *string `json:"location_label"`
	BalanceGrams  float64 `json:"balance_grams"`
}

var (
	errCatalogReferenceNotFound  = errors.New("catalog reference not found")
	errCatalogReferenceAmbiguous = errors.New("catalog reference is ambiguous")
	errCatalogUnavailable        = errors.New("material catalog unavailable")
)

type catalogUUIDValidator func(context.Context, string, string) error

func addInstanceReadRoutes(mux *http.ServeMux, store *sqliteInventory, validateCatalogUUID catalogUUIDValidator) {
	writeJSON := func(w http.ResponseWriter, code int, value any) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(value)
	}
	addInventoryMovementRoutes(mux, store)
	addInstanceMetadataRoutes(mux, store)
	addLocationSummaryRoutes(mux, store)
	mux.HandleFunc("POST /api/v1/instances", func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, mediaTypeErr := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if mediaTypeErr != nil || mediaType != "application/json" {
			writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "content_type_must_be_application_json"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var input struct {
			InstanceUUID string  `json:"instance_uuid"`
			MaterialUUID string  `json:"material_uuid"`
			PackageUUID  *string `json:"package_uuid"`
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

		input.InstanceUUID = strings.ToLower(input.InstanceUUID)
		input.MaterialUUID = strings.ToLower(input.MaterialUUID)
		if !officialInventoryUUID(input.InstanceUUID) || !officialInventoryUUID(input.MaterialUUID) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_uuid"})
			return
		}
		if input.PackageUUID != nil {
			*input.PackageUUID = strings.ToLower(*input.PackageUUID)
			if !officialInventoryUUID(*input.PackageUUID) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_package_uuid"})
				return
			}
		}
		if validateCatalogUUID == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "material_catalog_unavailable"})
			return
		}
		writeCatalogError := func(err error, referenceType string) {
			switch {
			case errors.Is(err, errCatalogReferenceNotFound):
				writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": referenceType + "_not_found"})
			case errors.Is(err, errCatalogReferenceAmbiguous):
				writeJSON(w, http.StatusConflict, map[string]string{"error": "ambiguous_" + referenceType + "_uuid"})
			default:
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "material_catalog_unavailable"})
			}
		}
		if err := validateCatalogUUID(r.Context(), "materials", input.MaterialUUID); err != nil {
			writeCatalogError(err, "material")
			return
		}
		if input.PackageUUID != nil {
			if err := validateCatalogUUID(r.Context(), "material-packages", *input.PackageUUID); err != nil {
				writeCatalogError(err, "package")
				return
			}
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		createdAt := time.Now().UTC().Format(time.RFC3339Nano)
		result, err := store.db.ExecContext(ctx, `INSERT INTO material_instances(instance_uuid,material_uuid,package_uuid,created_at) VALUES(?,?,?,?) ON CONFLICT(instance_uuid) DO NOTHING`, input.InstanceUUID, input.MaterialUUID, input.PackageUUID, createdAt)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		inserted, err := result.RowsAffected()
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "inventory_unavailable"})
			return
		}
		if inserted == 0 {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "instance_uuid_already_exists"})
			return
		}
		writeJSON(w, http.StatusCreated, instanceView{
			InstanceUUID: input.InstanceUUID,
			MaterialUUID: &input.MaterialUUID,
			PackageUUID:  input.PackageUUID,
			CreatedAt:    createdAt,
		})
	})
	mux.HandleFunc("GET /api/v1/instances", func(w http.ResponseWriter, r *http.Request) {
		limit, offset := 25, 0
		if raw := r.URL.Query().Get("limit"); raw != "" {
			v, err := strconv.Atoi(raw)
			if err != nil || v < 1 || v > 100 {
				http.Error(w, "limit must be 1..100", 400)
				return
			}
			limit = v
		}
		if raw := r.URL.Query().Get("offset"); raw != "" {
			v, err := strconv.Atoi(raw)
			if err != nil || v < 0 || v > 100000000 {
				http.Error(w, "invalid offset", 400)
				return
			}
			offset = v
		}
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		location := strings.TrimSpace(r.URL.Query().Get("location"))
		if len(q) > 200 || len(location) > 200 {
			http.Error(w, "filter too long", http.StatusBadRequest)
			return
		}
		allowed := map[string]bool{"limit": true, "offset": true, "q": true, "location": true}
		for key, values := range r.URL.Query() {
			if !allowed[key] || len(values) != 1 {
				http.Error(w, "invalid inventory parameter", http.StatusBadRequest)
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
		var total int
		const filters = ` WHERE (?='' OR
			LOWER(i.instance_uuid) LIKE LOWER(?) ESCAPE '\' OR
			LOWER(COALESCE(i.material_uuid,'')) LIKE LOWER(?) ESCAPE '\' OR
			LOWER(COALESCE(m.alias,'')) LIKE LOWER(?) ESCAPE '\' OR
			LOWER(COALESCE(m.location_label,'')) LIKE LOWER(?) ESCAPE '\')
			AND (?='' OR LOWER(COALESCE(m.location_label,'')) LIKE LOWER(?) ESCAPE '\')`
		from := ` FROM material_instances i LEFT JOIN instance_metadata m ON m.instance_uuid=i.instance_uuid`
		args := []any{q, qPattern, qPattern, qPattern, qPattern, location, locationPattern}
		if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*)"+from+filters, args...).Scan(&total); err != nil {
			http.Error(w, "inventory unavailable", 503)
			return
		}
		rows, err := store.db.QueryContext(ctx, `SELECT i.instance_uuid,i.material_uuid,i.package_uuid,i.created_at,m.alias,m.location_label,COALESCE((SELECT SUM(delta_grams) FROM inventory_movements WHERE instance_uuid=i.instance_uuid),0)`+from+filters+" ORDER BY i.created_at,i.instance_uuid LIMIT ? OFFSET ?", append(args, limit, offset)...)
		if err != nil {
			http.Error(w, "inventory unavailable", 503)
			return
		}
		defer rows.Close()
		items := make([]instanceView, 0)
		for rows.Next() {
			var row instanceView
			var material, pkg, alias, location sql.NullString
			if err := rows.Scan(&row.InstanceUUID, &material, &pkg, &row.CreatedAt, &alias, &location, &row.BalanceGrams); err != nil {
				http.Error(w, "inventory unavailable", 503)
				return
			}
			if material.Valid {
				row.MaterialUUID = &material.String
			}
			if pkg.Valid {
				row.PackageUUID = &pkg.String
			}
			if alias.Valid {
				row.Alias = &alias.String
			}
			if location.Valid {
				row.LocationLabel = &location.String
			}
			items = append(items, row)
		}
		if rows.Err() != nil {
			http.Error(w, "inventory unavailable", 503)
			return
		}
		writeJSON(w, 200, map[string]any{"total": total, "limit": limit, "offset": offset, "items": items, "read_only": false})
	})
	mux.HandleFunc("GET /api/v1/instances/{uuid}", func(w http.ResponseWriter, r *http.Request) {
		uid := strings.ToLower(r.PathValue("uuid"))
		if !officialInventoryUUID(uid) {
			http.NotFound(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		var row instanceView
		var material, pkg, alias, location sql.NullString
		err := store.db.QueryRowContext(ctx, `SELECT i.instance_uuid,i.material_uuid,i.package_uuid,i.created_at,m.alias,m.location_label,COALESCE((SELECT SUM(delta_grams) FROM inventory_movements WHERE instance_uuid=i.instance_uuid),0) FROM material_instances i LEFT JOIN instance_metadata m ON m.instance_uuid=i.instance_uuid WHERE i.instance_uuid=?`, uid).Scan(&row.InstanceUUID, &material, &pkg, &row.CreatedAt, &alias, &location, &row.BalanceGrams)
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "inventory unavailable", 503)
			return
		}
		if material.Valid {
			row.MaterialUUID = &material.String
		}
		if pkg.Valid {
			row.PackageUUID = &pkg.String
		}
		if alias.Valid {
			row.Alias = &alias.String
		}
		if location.Valid {
			row.LocationLabel = &location.String
		}
		writeJSON(w, 200, row)
	})
}

func catalogUUIDValidatorFor(client *http.Client, baseURL string) catalogUUIDValidator {
	return func(ctx context.Context, entity, uuid string) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+"/api/v1/uuid/"+entity+"/"+uuid, nil)
		if err != nil {
			return fmt.Errorf("%w: %v", errCatalogUnavailable, err)
		}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("%w: %v", errCatalogUnavailable, err)
		}
		defer resp.Body.Close()
		switch resp.StatusCode {
		case http.StatusOK:
			return nil
		case http.StatusNotFound:
			return errCatalogReferenceNotFound
		case http.StatusConflict:
			return errCatalogReferenceAmbiguous
		default:
			return fmt.Errorf("%w: unexpected catalog status %d", errCatalogUnavailable, resp.StatusCode)
		}
	}
}

func officialInventoryUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
		} else if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return s[14] >= '1' && s[14] <= '8' && (s[19] == '8' || s[19] == '9' || s[19] == 'a' || s[19] == 'b')
}

func escapeLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}
