package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestInventoryPageAndProxy(t *testing.T) {
	const instanceUUID = "123e4567-e89b-42d3-a456-426614174000"
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/instances":
			if r.URL.Query().Get("limit") != "25" || r.URL.Query().Get("offset") != "0" {
				t.Errorf("unexpected list query: %s", r.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"total":0,"limit":25,"offset":0,"items":[],"read_only":true}`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/instances":
			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("content type was not forwarded")
			}
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read request: %v", err)
			}
			var payload map[string]string
			if err := json.Unmarshal(body, &payload); err != nil || payload["instance_uuid"] != instanceUUID {
				t.Errorf("unexpected registration body %s: %v", body, err)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"instance_uuid":"`+instanceUUID+`"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/instances/"+instanceUUID:
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"instance_uuid":"`+instanceUUID+`"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/instances/"+instanceUUID+"/movements":
			if r.URL.Query().Get("limit") != "25" || r.URL.Query().Get("offset") != "0" {
				t.Errorf("unexpected movement query: %s", r.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"instance_uuid":"`+instanceUUID+`","total":0,"limit":25,"offset":0,"balance_grams":0,"items":[]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/instances/"+instanceUUID+"/movements":
			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("movement content type was not forwarded")
			}
			body, err := io.ReadAll(r.Body)
			if err != nil || !strings.Contains(string(body), `"delta_grams":10`) {
				t.Errorf("unexpected movement body %s: %v", body, err)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"movement_id":1}`)
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/instances/"+instanceUUID+"/metadata":
			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("metadata content type was not forwarded")
			}
			body, err := io.ReadAll(r.Body)
			if err != nil || !strings.Contains(string(body), `"location_label":"Shelf A-3"`) {
				t.Errorf("unexpected metadata body %s: %v", body, err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"instance_uuid":"`+instanceUUID+`","alias":"Spool","location_label":"Shelf A-3"}`)
		default:
			http.Error(w, "unexpected backend request", http.StatusNotFound)
		}
	}))
	defer backend.Close()

	mux := http.NewServeMux()
	addInventoryPage(mux, backend.URL)
	addHomePage(mux)
	for path, expected := range map[string]string{
		"/inventory":    "Material inventory",
		"/inventory.js": "registerInstance",
		"/nfc.js":       "application/vnd.openprinttag",
		"/":             "Open inventory",
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), expected) {
			t.Fatalf("%s failed: status=%d", path, w.Code)
		}
	}

	list := httptest.NewRecorder()
	mux.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/inventory/instances?limit=25&offset=0", nil))
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"total":0`) {
		t.Fatalf("list proxy failed: %d %s", list.Code, list.Body.String())
	}
	create := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/inventory/instances", strings.NewReader(`{"instance_uuid":"`+instanceUUID+`"}`))
	request.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(create, request)
	if create.Code != http.StatusCreated {
		t.Fatalf("registration proxy failed: %d %s", create.Code, create.Body.String())
	}
	detail := httptest.NewRecorder()
	mux.ServeHTTP(detail, httptest.NewRequest(http.MethodGet, "/api/inventory/instances/"+strings.ToUpper(instanceUUID), nil))
	if detail.Code != http.StatusOK {
		t.Fatalf("detail proxy failed: %d %s", detail.Code, detail.Body.String())
	}
	movements := httptest.NewRecorder()
	mux.ServeHTTP(movements, httptest.NewRequest(http.MethodGet, "/api/inventory/instances/"+instanceUUID+"/movements?limit=25&offset=0", nil))
	if movements.Code != http.StatusOK || !strings.Contains(movements.Body.String(), `"balance_grams":0`) {
		t.Fatalf("movement history proxy failed: %d %s", movements.Code, movements.Body.String())
	}
	record := httptest.NewRecorder()
	movementRequest := httptest.NewRequest(http.MethodPost, "/api/inventory/instances/"+instanceUUID+"/movements", strings.NewReader(`{"delta_grams":10,"reason":"received"}`))
	movementRequest.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(record, movementRequest)
	if record.Code != http.StatusCreated {
		t.Fatalf("movement proxy failed: %d %s", record.Code, record.Body.String())
	}
	metadata := httptest.NewRecorder()
	metadataRequest := httptest.NewRequest(http.MethodPut, "/api/inventory/instances/"+instanceUUID+"/metadata", strings.NewReader(`{"alias":"Spool","location_label":"Shelf A-3"}`))
	metadataRequest.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(metadata, metadataRequest)
	if metadata.Code != http.StatusOK || !strings.Contains(metadata.Body.String(), "Shelf A-3") {
		t.Fatalf("metadata proxy failed: %d %s", metadata.Code, metadata.Body.String())
	}
}

func TestInventoryProxyRejectsInvalidRequests(t *testing.T) {
	mux := http.NewServeMux()
	addInventoryPage(mux, "http://127.0.0.1:1")
	for _, path := range []string{
		"/api/inventory/instances?limit=101",
		"/api/inventory/instances?unexpected=x",
		"/api/inventory/instances/not-a-uuid",
		"/api/inventory/instances/123e4567-e89b-42d3-a456-426614174000/movements?limit=101",
		"/api/inventory/instances/not-a-uuid/movements",
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusBadRequest && w.Code != http.StatusNotFound {
			t.Errorf("%s: got status %d", path, w.Code)
		}
	}
}

func TestInventoryTranslationsCoverPageAndScript(t *testing.T) {
	page, err := inventoryPage.ReadFile("static/inventory.html")
	if err != nil {
		t.Fatal(err)
	}
	script, err := inventoryPage.ReadFile("static/inventory.js")
	if err != nil {
		t.Fatal(err)
	}
	nfcScript, err := inventoryPage.ReadFile("static/nfc.js")
	if err != nil {
		t.Fatal(err)
	}
	home, err := homePage.ReadFile("static/index.html")
	if err != nil {
		t.Fatal(err)
	}
	materials, err := materialsPage.ReadFile("static/materials.html")
	if err != nil {
		t.Fatal(err)
	}
	i18nScript, err := translations.ReadFile("static/i18n.js")
	if err != nil {
		t.Fatal(err)
	}
	keyPattern := regexp.MustCompile(`(?:data-i18n(?:-[a-z-]+)?|\bt)\s*(?:=|\()\s*["']([A-Za-z0-9_]+)["']`)
	mapValuePattern := regexp.MustCompile(`:\s*'([A-Za-z0-9_]+)'`)
	keys := map[string]bool{}
	for _, source := range [][]byte{page, script, nfcScript, home, materials} {
		for _, match := range keyPattern.FindAllSubmatch(source, -1) {
			keys[string(match[1])] = true
		}
	}
	originalStart := bytes.Index(i18nScript, []byte("const original={"))
	if originalStart < 0 {
		t.Fatal("translation source map not found")
	}
	originalEnd := bytes.Index(i18nScript[originalStart:], []byte("};"))
	if originalEnd < 0 {
		t.Fatal("translation source map is not closed")
	}
	for _, match := range mapValuePattern.FindAllSubmatch(i18nScript[originalStart:originalStart+originalEnd], -1) {
		keys[string(match[1])] = true
	}
	for _, key := range []string{
		"unknownBrand", "unnamedMaterial", "colorUnavailable", "lessDetails", "loadingMaterialDetails",
		"uuidMismatch", "manufacturerField", "materialField", "classField", "typeField", "abbreviationField",
		"uuidField", "slugField", "primaryColorField", "tagsField", "certificationsField", "sourceField",
		"preheat_temperature", "min_chamber_temperature", "ideal_chamber_temperature", "max_chamber_temperature",
		"matte", "silk", "recycled", "transparent", "translucent", "antibacterial",
	} {
		keys[key] = true
	}
	for _, key := range []string{
		"errorInvalidUuid", "errorInvalidPackageUuid", "errorMaterialNotFound", "errorPackageNotFound",
		"errorAmbiguousMaterial", "errorAmbiguousPackage", "errorDuplicateInstance",
		"errorCatalogUnavailable", "errorInventoryUnavailable", "errorRegistration",
		"errorChooseMaterial", "materialSearchUnavailable", "uuidGenerated", "uuidGenerationUnavailable",
		"materialCount", "materialCountOne", "instanceCount", "instanceCountOne",
		"pageNumber", "colorLabel", "unspecified", "sourceField",
		"nfcPermissionDenied", "nfcUnsupported", "nfcSecureContext", "nfcReadFailed",
	} {
		keys[key] = true
	}
	for _, language := range []string{"de", "en", "fr"} {
		data, err := translations.ReadFile("static/i18n/" + language + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var dictionary map[string]string
		if err := json.Unmarshal(data, &dictionary); err != nil {
			t.Fatalf("%s dictionary: %v", language, err)
		}
		for key := range keys {
			if dictionary[key] == "" {
				t.Errorf("%s translation missing %q", language, key)
			}
		}
	}
}

func TestInventoryProxyListQueryForwarding(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != (url.Values{"limit": {"10"}, "offset": {"5"}}).Encode() {
			t.Errorf("query not forwarded: %s", r.URL.RawQuery)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer backend.Close()
	mux := http.NewServeMux()
	addInventoryPage(mux, backend.URL)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/inventory/instances?offset=5&limit=10", nil))
	if w.Code != http.StatusNoContent {
		t.Fatalf("proxy status=%d", w.Code)
	}
}

func TestInventoryProxyForwardsFiltersAndSummary(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/instances":
			if r.URL.Query().Get("q") != "spool" || r.URL.Query().Get("location") != "shelf a" || r.URL.Query().Get("limit") != "10" {
				t.Errorf("inventory filters not forwarded: %s", r.URL.RawQuery)
			}
		case "/api/v1/inventory/summary":
			if r.URL.Query().Get("q") != "spool" || r.URL.Query().Get("location") != "shelf a" || r.URL.Query().Get("offset") != "25" {
				t.Errorf("summary filters not forwarded: %s", r.URL.RawQuery)
			}
		default:
			http.Error(w, "unexpected backend path", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"total":0,"items":[]}`)
	}))
	defer backend.Close()
	mux := http.NewServeMux()
	addInventoryPage(mux, backend.URL)
	for _, path := range []string{
		"/api/inventory/instances?q=spool&location=shelf%20a&limit=10",
		"/api/inventory/summary?q=spool&location=shelf%20a&offset=25",
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK {
			t.Errorf("%s: status=%d body=%s", path, w.Code, w.Body.String())
		}
	}
	for _, path := range []string{
		"/api/inventory/instances?location=" + strings.Repeat("x", 201),
		"/api/inventory/summary?unknown=x",
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: got status %d, want 400", path, w.Code)
		}
	}
}
