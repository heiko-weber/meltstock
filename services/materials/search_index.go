package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type searchMaterial struct {
	UUID          string   `json:"uuid"`
	Path          string   `json:"path"`
	Name          string   `json:"name"`
	Slug          string   `json:"slug"`
	BrandSlug     string   `json:"brand_slug"`
	MaterialClass string   `json:"material_class"`
	MaterialType  string   `json:"material_type"`
	ColorRGBA     string   `json:"color_rgba"`
	Tags          []string `json:"tags"`
}
type searchIndex struct {
	Format            string           `json:"format"`
	DatabaseGitCommit string           `json:"database_git_commit"`
	SchemaGitCommit   string           `json:"schema_git_commit"`
	UUIDIndexSHA256   string           `json:"uuid_index_sha256"`
	Count             int              `json:"count"`
	Items             []searchMaterial `json:"items"`
}

func loadSearchIndex(path string) (*searchIndex, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var idx searchIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, err
	}
	if idx.Format != "meltstock-material-search-v1" || idx.Count != len(idx.Items) || idx.DatabaseGitCommit == "" || idx.SchemaGitCommit == "" {
		return nil, fmt.Errorf("invalid search index metadata")
	}
	seen := make(map[string]bool, len(idx.Items))
	for _, m := range idx.Items {
		if !officialUUID.MatchString(m.UUID) || !validEntityPath("materials", m.Path) || seen[strings.ToLower(m.UUID)] {
			return nil, fmt.Errorf("invalid or duplicate material in search index")
		}
		seen[strings.ToLower(m.UUID)] = true
	}
	if !sort.SliceIsSorted(idx.Items, func(i, j int) bool {
		a, b := idx.Items[i], idx.Items[j]
		ak, bk := strings.ToLower(a.BrandSlug), strings.ToLower(b.BrandSlug)
		if ak != bk {
			return ak < bk
		}
		an, bn := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if an != bn {
			return an < bn
		}
		return a.UUID < b.UUID
	}) {
		return nil, fmt.Errorf("search index is not sorted")
	}
	return &idx, nil
}
