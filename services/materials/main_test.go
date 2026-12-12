package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCatalogReadOnlyAndPreservesBytes(t *testing.T) {
	dir := t.TempDir()
	source := []byte("# official-format YAML, preserved byte-for-byte\nname: Test\nunknown_future:\n  nested: true\n")
	if err := os.WriteFile(filepath.Join(dir, "sample.yaml"), source, 0600); err != nil {
		t.Fatal(err)
	}
	handler := router(dir)
	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest("GET", "/api/v1/materials", nil))
	if list.Code != 200 {
		t.Fatal(list.Code, list.Body.String())
	}
	var result struct {
		Count int            `json:"count"`
		Items []materialFile `json:"items"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Count != 1 || len(result.Items) != 1 {
		t.Fatalf("result=%+v", result)
	}
	sum := sha256.Sum256(source)
	id := hex.EncodeToString(sum[:])
	if result.Items[0].ID != id {
		t.Fatal("incorrect content ID")
	}
	read := httptest.NewRecorder()
	handler.ServeHTTP(read, httptest.NewRequest("GET", "/api/v1/materials/"+id, nil))
	if read.Code != 200 || read.Body.String() != string(source) {
		t.Fatalf("read=%d %s", read.Code, read.Body.String())
	}
	reject := httptest.NewRecorder()
	handler.ServeHTTP(reject, httptest.NewRequest("POST", "/api/v1/materials", nil))
	if reject.Code != 405 {
		t.Fatalf("unexpected mutation route %d", reject.Code)
	}
}
func TestInvalidID(t *testing.T) {
	response := httptest.NewRecorder()
	router(t.TempDir()).ServeHTTP(response, httptest.NewRequest("GET", "/api/v1/materials/../../etc/passwd", nil))
	if response.Code == 200 {
		t.Fatal("path traversal accepted")
	}
}
