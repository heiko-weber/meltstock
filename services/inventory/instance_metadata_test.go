package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInstanceMetadataCanBeUpdatedAndCleared(t *testing.T) {
	const instanceUUID = "123e4567-e89b-42d3-a456-426614174000"
	store, err := openSQLiteInventory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.close()
	if _, err := store.db.Exec("INSERT INTO material_instances(instance_uuid,created_at) VALUES(?,?)", instanceUUID, "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	addInstanceReadRoutes(mux, store, func(context.Context, string, string) error { return nil })

	update := func(body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPut, "/api/v1/instances/"+instanceUUID+"/metadata", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}
	response := update(`{"alias":"  Workshop spool  ","location_label":"  Shelf A-3 "}`)
	if response.Code != http.StatusOK {
		t.Fatalf("metadata update status=%d body=%s", response.Code, response.Body.String())
	}
	var updated instanceMetadataView
	if err := json.Unmarshal(response.Body.Bytes(), &updated); err != nil || updated.Alias == nil || *updated.Alias != "Workshop spool" || updated.LocationLabel == nil || *updated.LocationLabel != "Shelf A-3" || updated.UpdatedAt == "" {
		t.Fatalf("unexpected metadata response: %+v err=%v", updated, err)
	}
	list := httptest.NewRecorder()
	mux.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/v1/instances", nil))
	var inventory struct {
		Items []instanceView `json:"items"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &inventory); err != nil || list.Code != http.StatusOK || len(inventory.Items) != 1 || inventory.Items[0].Alias == nil || *inventory.Items[0].Alias != "Workshop spool" || inventory.Items[0].LocationLabel == nil || *inventory.Items[0].LocationLabel != "Shelf A-3" {
		t.Fatalf("metadata missing from instance list: %+v err=%v", inventory, err)
	}

	response = update(`{"alias":"","location_label":"   "}`)
	if response.Code != http.StatusOK {
		t.Fatalf("metadata clear status=%d body=%s", response.Code, response.Body.String())
	}
	if err := json.Unmarshal(response.Body.Bytes(), &updated); err != nil || updated.Alias != nil || updated.LocationLabel != nil {
		t.Fatalf("cleared metadata was not returned as null: %+v err=%v", updated, err)
	}
	detail := httptest.NewRecorder()
	mux.ServeHTTP(detail, httptest.NewRequest(http.MethodGet, "/api/v1/instances/"+instanceUUID, nil))
	var instance instanceView
	if err := json.Unmarshal(detail.Body.Bytes(), &instance); err != nil || detail.Code != http.StatusOK || instance.Alias != nil || instance.LocationLabel != nil {
		t.Fatalf("cleared metadata remains in instance detail: %+v err=%v", instance, err)
	}
}

func TestInstanceMetadataRejectsInvalidUpdates(t *testing.T) {
	const instanceUUID = "123e4567-e89b-42d3-a456-426614174000"
	store, err := openSQLiteInventory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.close()
	if _, err := store.db.Exec("INSERT INTO material_instances(instance_uuid,created_at) VALUES(?,?)", instanceUUID, "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	addInstanceMetadataRoutes(mux, store)
	longAlias := strings.Repeat("a", 121)
	for _, test := range []struct {
		name        string
		uuid        string
		body        string
		contentType string
		status      int
	}{
		{name: "unknown instance", uuid: "123e4567-e89b-42d3-a456-426614174001", body: `{"alias":"","location_label":""}`, contentType: "application/json", status: http.StatusNotFound},
		{name: "invalid UUID", uuid: "not-a-uuid", body: `{"alias":"","location_label":""}`, contentType: "application/json", status: http.StatusNotFound},
		{name: "missing field", uuid: instanceUUID, body: `{"alias":"spool"}`, contentType: "application/json", status: http.StatusBadRequest},
		{name: "too-long alias", uuid: instanceUUID, body: `{"alias":"` + longAlias + `","location_label":""}`, contentType: "application/json", status: http.StatusBadRequest},
		{name: "unknown field", uuid: instanceUUID, body: `{"alias":"","location_label":"","extra":"value"}`, contentType: "application/json", status: http.StatusBadRequest},
		{name: "wrong content type", uuid: instanceUUID, body: `{"alias":"","location_label":""}`, contentType: "text/plain", status: http.StatusUnsupportedMediaType},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPut, "/api/v1/instances/"+test.uuid+"/metadata", strings.NewReader(test.body))
			request.Header.Set("Content-Type", test.contentType)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != test.status {
				t.Fatalf("status=%d want=%d body=%s", response.Code, test.status, response.Body.String())
			}
		})
	}
}
