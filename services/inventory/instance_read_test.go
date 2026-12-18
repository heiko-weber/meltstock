package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmptyInstanceReadAPI(t *testing.T) {
	db, err := openSQLiteInventory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.close()
	mux := http.NewServeMux()
	addInstanceReadRoutes(mux, db, func(_ context.Context, _, _ string) error { return nil })
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/instances", nil))
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	var response struct {
		Total    int            `json:"total"`
		Items    []instanceView `json:"items"`
		ReadOnly bool           `json:"read_only"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Total != 0 || len(response.Items) != 0 || response.ReadOnly {
		t.Fatalf("invalid response: %+v %v", response, err)
	}
	for _, path := range []string{"/api/v1/instances?limit=101", "/api/v1/instances?offset=-1"} {
		w = httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 400 {
			t.Fatalf("%s status %d", path, w.Code)
		}
	}
}

func TestInstanceFiltersAndLocationSummary(t *testing.T) {
	const materialUUID = "123e4567-e89b-42d3-a456-426614174001"
	db, err := openSQLiteInventory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.close()
	for _, instance := range []struct {
		uuid, alias, location string
	}{
		{"123e4567-e89b-42d3-a456-426614174010", "Spool One", "Shelf A"},
		{"123e4567-e89b-42d3-a456-426614174011", "Backup", "Shelf A"},
		{"123e4567-e89b-42d3-a456-426614174012", "Spool Two", "Box B"},
	} {
		if _, err := db.db.Exec(`INSERT INTO material_instances(instance_uuid,material_uuid,created_at) VALUES(?,?,?)`, instance.uuid, materialUUID, "2025-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.db.Exec(`INSERT INTO instance_metadata(instance_uuid,alias,location_label,updated_at) VALUES(?,?,?,?)`, instance.uuid, instance.alias, instance.location, "2025-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	for _, movement := range []struct {
		uuid  string
		delta float64
	}{
		{"123e4567-e89b-42d3-a456-426614174010", 100},
		{"123e4567-e89b-42d3-a456-426614174011", -20},
		{"123e4567-e89b-42d3-a456-426614174012", 50},
	} {
		if _, err := db.db.Exec(`INSERT INTO inventory_movements(instance_uuid,delta_grams,reason,occurred_at) VALUES(?,?,?,?)`, movement.uuid, movement.delta, "test", "2025-01-01T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	addInstanceReadRoutes(mux, db, func(_ context.Context, _, _ string) error { return nil })

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/instances?q=spool&location=shelf", nil))
	var list struct {
		Total int            `json:"total"`
		Items []instanceView `json:"items"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &list) != nil || list.Total != 1 || len(list.Items) != 1 || list.Items[0].Alias == nil || *list.Items[0].Alias != "Spool One" {
		t.Fatalf("unexpected filtered instances: status=%d body=%s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/instances?q=%25", nil))
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &list) != nil || list.Total != 0 {
		t.Fatalf("LIKE wildcard was not escaped: status=%d body=%s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/inventory/summary?location=shelf", nil))
	var summary struct {
		Total int `json:"total"`
		Items []struct {
			LocationLabel *string `json:"location_label"`
			MaterialUUID  *string `json:"material_uuid"`
			InstanceCount int     `json:"instance_count"`
			BalanceGrams  float64 `json:"balance_grams"`
		} `json:"items"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &summary) != nil || summary.Total != 1 || len(summary.Items) != 1 {
		t.Fatalf("unexpected location summary: status=%d body=%s", w.Code, w.Body.String())
	}
	item := summary.Items[0]
	if item.LocationLabel == nil || *item.LocationLabel != "Shelf A" || item.MaterialUUID == nil || *item.MaterialUUID != materialUUID || item.InstanceCount != 2 || item.BalanceGrams != 80 {
		t.Fatalf("incorrect location summary: %+v", item)
	}
	for _, path := range []string{"/api/v1/instances?unknown=x", "/api/v1/instances?q=a&q=b", "/api/v1/inventory/summary?limit=101"} {
		w = httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s status %d, want 400", path, w.Code)
		}
	}
}

func TestInstanceRegistrationValidatesAndPersists(t *testing.T) {
	const instanceUUID = "123e4567-e89b-42d3-a456-426614174000"
	const materialUUID = "123e4567-e89b-42d3-a456-426614174001"
	const packageUUID = "123e4567-e89b-42d3-a456-426614174002"
	catalog := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/uuid/materials/"+materialUUID && r.URL.Path != "/api/v1/uuid/material-packages/"+packageUUID {
			t.Errorf("unexpected catalog path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer catalog.Close()

	db, err := openSQLiteInventory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.close()
	mux := http.NewServeMux()
	addInstanceReadRoutes(mux, db, catalogUUIDValidatorFor(catalog.Client(), catalog.URL))

	request := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/api/v1/instances", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		mux.ServeHTTP(w, r)
		return w
	}
	w := request(`{"instance_uuid":"` + instanceUUID + `","material_uuid":"` + materialUUID + `","package_uuid":"` + packageUUID + `"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("registration status %d: %s", w.Code, w.Body.String())
	}
	var response instanceView
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.InstanceUUID != instanceUUID || response.MaterialUUID == nil || *response.MaterialUUID != materialUUID || response.PackageUUID == nil || *response.PackageUUID != packageUUID {
		t.Fatalf("invalid create response: %+v %v", response, err)
	}
	w = request(`{"instance_uuid":"` + instanceUUID + `","material_uuid":"` + materialUUID + `"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("duplicate registration status %d", w.Code)
	}

	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/instances", nil))
	var list struct {
		Total int `json:"total"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || list.Total != 1 {
		t.Fatalf("instance was not persisted: %+v %v", list, err)
	}
}

func TestInstanceRegistrationRejectsInvalidUUIDAndCatalogReferences(t *testing.T) {
	const materialUUID = "123e4567-e89b-42d3-a456-426614174001"
	for _, test := range []struct {
		name           string
		catalogStatus  int
		instanceUUID   string
		packageUUID    string
		packageStatus  int
		expectedStatus int
	}{
		{name: "invalid UUID", catalogStatus: http.StatusOK, instanceUUID: "not-a-uuid", expectedStatus: http.StatusBadRequest},
		{name: "invalid package UUID", catalogStatus: http.StatusOK, instanceUUID: "123e4567-e89b-42d3-a456-426614174000", packageUUID: "not-a-uuid", expectedStatus: http.StatusBadRequest},
		{name: "unknown material", catalogStatus: http.StatusNotFound, instanceUUID: "123e4567-e89b-42d3-a456-426614174000", expectedStatus: http.StatusUnprocessableEntity},
		{name: "unknown package", catalogStatus: http.StatusOK, packageStatus: http.StatusNotFound, instanceUUID: "123e4567-e89b-42d3-a456-426614174000", packageUUID: "123e4567-e89b-42d3-a456-426614174002", expectedStatus: http.StatusUnprocessableEntity},
		{name: "ambiguous material", catalogStatus: http.StatusConflict, instanceUUID: "123e4567-e89b-42d3-a456-426614174000", expectedStatus: http.StatusConflict},
		{name: "catalog unavailable", catalogStatus: http.StatusServiceUnavailable, instanceUUID: "123e4567-e89b-42d3-a456-426614174000", expectedStatus: http.StatusServiceUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			catalog := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				status := test.catalogStatus
				if strings.HasPrefix(r.URL.Path, "/api/v1/uuid/material-packages/") && test.packageStatus != 0 {
					status = test.packageStatus
				}
				w.WriteHeader(status)
			}))
			defer catalog.Close()
			db, err := openSQLiteInventory(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer db.close()
			mux := http.NewServeMux()
			addInstanceReadRoutes(mux, db, catalogUUIDValidatorFor(catalog.Client(), catalog.URL))

			body := `{"instance_uuid":"` + test.instanceUUID + `","material_uuid":"` + materialUUID + `"`
			if test.packageUUID != "" {
				body += `,"package_uuid":"` + test.packageUUID + `"`
			}
			body += `}`
			r := httptest.NewRequest(http.MethodPost, "/api/v1/instances", strings.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != test.expectedStatus {
				t.Fatalf("status %d, want %d: %s", w.Code, test.expectedStatus, w.Body.String())
			}
			var count int
			if err := db.db.QueryRow("SELECT COUNT(*) FROM material_instances").Scan(&count); err != nil || count != 0 {
				t.Fatalf("invalid registration was persisted: count=%d err=%v", count, err)
			}
		})
	}
}
