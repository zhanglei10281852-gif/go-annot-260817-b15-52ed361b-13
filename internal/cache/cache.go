// Package cache provides a file-based JSON cache that enables resumable
// computation: intermediate results are saved after each pipeline step so an
// interrupted run can continue from the last checkpoint.
package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ErrNotFound is returned when a cache key does not have a stored entry.
var ErrNotFound = errors.New("cache: entry not found")

// Entry wraps cached data with metadata for integrity verification.
type Entry struct {
	Key       string    `json:"key"`
	Step      string    `json:"step"`
	Data      string    `json:"data"` // JSON-encoded payload
	Checksum  string    `json:"checksum"`
	CreatedAt time.Time `json:"created_at"`
}

// Cache is a directory-backed key-value store. It is safe for concurrent use.
type Cache struct {
	dir string
	mu  sync.RWMutex
}

// New creates a Cache rooted at dir, creating the directory if needed.
func New(dir string) (*Cache, error) {
	if dir == "" {
		return nil, errors.New("cache: directory path is empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("cache: cannot create directory %s: %w", dir, err)
	}
	return &Cache{dir: dir}, nil
}

// Key derives a deterministic cache key from arbitrary parts by SHA-256
// hashing their string representation. The same inputs always produce the
// same key, ensuring idempotent cache lookups.
func Key(parts ...interface{}) string {
	h := sha256.New()
	enc := json.NewEncoder(h)
	enc.SetEscapeHTML(false)
	for _, p := range parts {
		_ = enc.Encode(p)
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

// Save stores value under (step, key). The value is JSON-marshalled and a
// checksum is recorded for integrity verification on load.
func (c *Cache) Save(step, key string, value interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache: marshal error: %w", err)
	}

	entry := Entry{
		Key:       key,
		Step:      step,
		Data:      string(data),
		Checksum:  checksum(data),
		CreatedAt: time.Now().UTC(),
	}

	path := c.path(step, key)
	raw, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return fmt.Errorf("cache: marshal entry error: %w", err)
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("cache: write error: %w", err)
	}
	// Atomic rename for crash safety.
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("cache: rename error: %w", err)
	}
	return nil
}

// Load retrieves a cached entry and unmarshals it into out.
// Returns ErrNotFound if the entry does not exist.
func (c *Cache) Load(step, key string, out interface{}) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	raw, err := os.ReadFile(c.path(step, key))
	if os.IsNotExist(err) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("cache: read error: %w", err)
	}

	var entry Entry
	if err := json.Unmarshal(raw, &entry); err != nil {
		return fmt.Errorf("cache: unmarshal entry error: %w", err)
	}

	// Integrity check: recompute checksum of the stored data string.
	if checksum([]byte(entry.Data)) != entry.Checksum {
		return errors.New("cache: checksum mismatch — entry is corrupted")
	}

	if err := json.Unmarshal([]byte(entry.Data), out); err != nil {
		return fmt.Errorf("cache: unmarshal data error: %w", err)
	}
	return nil
}

// Exists reports whether a cache entry exists for (step, key).
func (c *Cache) Exists(step, key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, err := os.Stat(c.path(step, key))
	return err == nil
}

// Clear removes all cached entries.
func (c *Cache) Clear() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		_ = os.Remove(filepath.Join(c.dir, e.Name()))
	}
	return nil
}

// List returns metadata for all cached entries.
func (c *Cache) List() ([]Entry, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return nil, err
	}
	result := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(c.dir, e.Name()))
		if err != nil {
			continue
		}
		var entry Entry
		if json.Unmarshal(raw, &entry) == nil {
			result = append(result, entry)
		}
	}
	return result, nil
}

// path returns the filesystem path for a cache entry.
func (c *Cache) path(step, key string) string {
	return filepath.Join(c.dir, fmt.Sprintf("%s_%s.json", step, key))
}

// checksum computes a hex-encoded SHA-256 digest of data.
func checksum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
