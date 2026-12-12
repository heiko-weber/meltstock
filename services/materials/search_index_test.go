package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSearchIndexLoad(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "index.json")
	good := searchIndex{Format: "meltstock-material-search-v1", DatabaseGitCommit: "abc", SchemaGitCommit: "def", Count: 1, Items: []searchMaterial{{UUID: "123e4567-e89b-42d3-a456-426614174000", Path: "materials/example.yaml", Name: "PLA", BrandSlug: "brand"}}}
	b, _ := json.Marshal(good)
	if err := os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSearchIndex(p); err != nil {
		t.Fatal(err)
	}
	good.Items = append(good.Items, good.Items[0])
	good.Count = 2
	b, _ = json.Marshal(good)
	if err := os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSearchIndex(p); err == nil {
		t.Fatal("duplicate UUID accepted")
	}
}
