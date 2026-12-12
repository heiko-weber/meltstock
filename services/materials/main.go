package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The storage layer preserves original OpenPrintTag YAML bytes. No custom
// material fields or invented schema are introduced in WEB-2a.
type materialFile struct {
	ID     string `json:"id"`
	File   string `json:"file"`
	Bytes  int    `json:"bytes"`
	SHA256 string `json:"sha256"`
}
type catalog struct{ root string }

func (c catalog) list() ([]materialFile, error) {
	result := []materialFile{}
	err := filepath.WalkDir(c.root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".yaml" && ext != ".yml" {
			return nil
		}
		rel, err := filepath.Rel(c.root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		digest := sha256.Sum256(data)
		id := hex.EncodeToString(digest[:])
		result = append(result, materialFile{ID: id, File: filepath.ToSlash(rel), Bytes: len(data), SHA256: id})
		return nil
	})
	sort.Slice(result, func(i, j int) bool { return result[i].File < result[j].File })
	return result, err
}
func (c catalog) read(id string) ([]byte, bool, error) {
	if len(id) != 64 {
		return nil, false, nil
	}
	for _, ch := range id {
		if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') {
			return nil, false, nil
		}
	}
	items, err := c.list()
	if err != nil {
		return nil, false, err
	}
	for _, item := range items {
		if item.ID != id {
			continue
		}
		path := filepath.Join(c.root, filepath.FromSlash(item.File))
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, false, err
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != id {
			return nil, false, errors.New("material changed during read")
		}
		return data, true, nil
	}
	return nil, false, nil
}
func router(root string) http.Handler {
	c := catalog{root: root}
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]string{"service": "meltstock-materials", "status": "ok"})
	})
	mux.HandleFunc("GET /api/v1/info", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]string{"service": "meltstock-materials", "stage": "web-2a-read-only", "canonical_model": "OpenPrintTag", "validation": "not-yet-integrated"})
	})
	mux.HandleFunc("GET /api/v1/materials", func(w http.ResponseWriter, r *http.Request) {
		items, err := c.list()
		if err != nil {
			reply(w, 500, map[string]string{"error": "catalog unavailable"})
			return
		}
		reply(w, 200, map[string]any{"items": items, "count": len(items), "read_only": true})
	})
	mux.HandleFunc("GET /api/v1/materials/{id}", func(w http.ResponseWriter, r *http.Request) {
		data, ok, err := c.read(r.PathValue("id"))
		if err != nil {
			reply(w, 500, map[string]string{"error": "catalog unavailable"})
			return
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	})
	addUUIDRoutes(mux, os.Getenv("MATERIALS_UUID_INDEX"), os.Getenv("MATERIALS_CATALOG_ROOT"))
	addSearchRoutes(mux, searchIndexPath())
	addMaterialDetails(mux, os.Getenv("MATERIALS_DETAILS_INDEX"))
	return mux
}
func main() {
	root := os.Getenv("MATERIALS_DIR")
	if root == "" {
		root = "/data/materials"
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: ":8081", Handler: router(root), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
