package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInventoryMovementsUpdateBalanceAndRejectNegativeStock(t *testing.T) {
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
	addInstanceReadRoutes(mux, store, nil)

	post := func(body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/instances/"+instanceUUID+"/movements", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}
	received := post(`{"delta_grams":100.5,"reason":" opening stock "}`)
	if received.Code != http.StatusCreated {
		t.Fatalf("opening movement status=%d body=%s", received.Code, received.Body.String())
	}
	var first inventoryMovementView
	if err := json.Unmarshal(received.Body.Bytes(), &first); err != nil || first.BalanceAfterGrams != 100.5 || first.Reason != "opening stock" {
		t.Fatalf("invalid opening movement: %+v err=%v", first, err)
	}
	used := post(`{"delta_grams":-25.25,"reason":"used for a print"}`)
	if used.Code != http.StatusCreated {
		t.Fatalf("consumption movement status=%d body=%s", used.Code, used.Body.String())
	}
	var second inventoryMovementView
	if err := json.Unmarshal(used.Body.Bytes(), &second); err != nil || second.BalanceAfterGrams != 75.25 {
		t.Fatalf("invalid consumption movement: %+v err=%v", second, err)
	}
	rejected := post(`{"delta_grams":-75.26,"reason":"too much"}`)
	if rejected.Code != http.StatusUnprocessableEntity || !strings.Contains(rejected.Body.String(), "movement_would_make_negative") {
		t.Fatalf("negative balance was not rejected: %d %s", rejected.Code, rejected.Body.String())
	}
	var count int
	if err := store.db.QueryRow("SELECT COUNT(*) FROM inventory_movements").Scan(&count); err != nil || count != 2 {
		t.Fatalf("rejected movement was persisted: count=%d err=%v", count, err)
	}

	history := httptest.NewRecorder()
	mux.ServeHTTP(history, httptest.NewRequest(http.MethodGet, "/api/v1/instances/"+instanceUUID+"/movements", nil))
	if history.Code != http.StatusOK {
		t.Fatalf("history status=%d body=%s", history.Code, history.Body.String())
	}
	var response struct {
		Total        int                     `json:"total"`
		BalanceGrams float64                 `json:"balance_grams"`
		Items        []inventoryMovementView `json:"items"`
	}
	if err := json.Unmarshal(history.Body.Bytes(), &response); err != nil || response.Total != 2 || response.BalanceGrams != 75.25 || len(response.Items) != 2 || response.Items[0].BalanceAfterGrams != 75.25 || response.Items[1].BalanceAfterGrams != 100.5 {
		t.Fatalf("invalid movement history: %+v err=%v", response, err)
	}
	list := httptest.NewRecorder()
	mux.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/v1/instances", nil))
	var inventory struct {
		Items []instanceView `json:"items"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &inventory); err != nil || list.Code != http.StatusOK || len(inventory.Items) != 1 || inventory.Items[0].BalanceGrams != 75.25 {
		t.Fatalf("instance balance was not calculated: status=%d items=%+v err=%v", list.Code, inventory.Items, err)
	}
}

func TestInventoryMovementsValidateRequestAndInstance(t *testing.T) {
	const instanceUUID = "123e4567-e89b-42d3-a456-426614174000"
	store, err := openSQLiteInventory(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.close()
	mux := http.NewServeMux()
	addInstanceReadRoutes(mux, store, nil)
	for _, test := range []struct {
		name   string
		uuid   string
		body   string
		status int
	}{
		{name: "unknown instance", uuid: instanceUUID, body: `{"delta_grams":1,"reason":"stock"}`, status: http.StatusNotFound},
		{name: "zero delta", uuid: instanceUUID, body: `{"delta_grams":0,"reason":"stock"}`, status: http.StatusBadRequest},
		{name: "missing reason", uuid: instanceUUID, body: `{"delta_grams":1,"reason":"  "}`, status: http.StatusBadRequest},
		{name: "unknown field", uuid: instanceUUID, body: `{"delta_grams":1,"reason":"stock","actor":"me"}`, status: http.StatusBadRequest},
		{name: "invalid UUID", uuid: "not-a-uuid", body: `{"delta_grams":1,"reason":"stock"}`, status: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/v1/instances/"+test.uuid+"/movements", strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != test.status {
				t.Fatalf("status=%d want=%d body=%s", response.Code, test.status, response.Body.String())
			}
		})
	}
}
