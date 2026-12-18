package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// StorageStatus describes operational storage only. It is not a new
// OpenPrintTag material, package, or instance schema.
type StorageStatus struct {
	Format     string `json:"format"`
	CreatedUTC string `json:"created_utc"`
}

type inventoryStore struct {
	mu     sync.Mutex
	dir    string
	status StorageStatus
}

func openInventoryStore(dir string) (*inventoryStore, error) {
	if dir == "" {
		return nil, errors.New("inventory data directory is empty")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create inventory data directory: %w", err)
	}
	path := filepath.Join(dir, "storage.json")
	store := &inventoryStore{dir: dir}
	raw, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(raw, &store.status); err != nil {
			return nil, fmt.Errorf("read storage metadata: %w", err)
		}
		if store.status.Format != "meltstock-inventory-storage-v1" || store.status.CreatedUTC == "" {
			return nil, errors.New("unsupported inventory storage metadata")
		}
		return store, nil
	}
	if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read storage metadata: %w", err)
	}
	store.status = StorageStatus{Format: "meltstock-inventory-storage-v1", CreatedUTC: time.Now().UTC().Format(time.RFC3339Nano)}
	payload, err := json.MarshalIndent(store.status, "", "  ")
	if err != nil {
		return nil, err
	}
	payload = append(payload, '\n')
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, fmt.Errorf("initialize storage metadata: %w", err)
	}
	_, writeErr := f.Write(payload)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(path)
		if writeErr != nil {
			return nil, writeErr
		}
		return nil, closeErr
	}
	return store, nil
}
func (s *inventoryStore) statusSnapshot() StorageStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}
