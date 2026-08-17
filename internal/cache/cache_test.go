package cache

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestSaveLoad_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	c, err := New(dir)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	type data struct {
		Name  string  `json:"name"`
		Value float64 `json:"value"`
	}
	original := data{Name: "test", Value: 42.5}

	key := Key("step1", original)
	if err := c.Save("step1", key, &original); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	var loaded data
	if err := c.Load("step1", key, &loaded); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if loaded.Name != original.Name || loaded.Value != original.Value {
		t.Errorf("loaded = %+v, want %+v", loaded, original)
	}
}

func TestLoad_NotFound(t *testing.T) {
	dir := t.TempDir()
	c, _ := New(dir)

	var v interface{}
	err := c.Load("step", "nonexistent-key", &v)
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestKey_Deterministic(t *testing.T) {
	k1 := Key("clean", 500.0, 252)
	k2 := Key("clean", 500.0, 252)
	if k1 != k2 {
		t.Error("same inputs should produce same key")
	}

	k3 := Key("clean", 500.0, 253)
	if k1 == k3 {
		t.Error("different inputs should produce different keys")
	}
}

func TestExists(t *testing.T) {
	dir := t.TempDir()
	c, _ := New(dir)

	key := Key("test")
	if c.Exists("step", key) {
		t.Error("Exists should return false for non-existent entry")
	}

	_ = c.Save("step", key, map[string]int{"a": 1})
	if !c.Exists("step", key) {
		t.Error("Exists should return true after Save")
	}
}

func TestConcurrentAccess(t *testing.T) {
	dir := t.TempDir()
	c, _ := New(dir)

	var wg sync.WaitGroup
	errs := make(chan error, 20)

	// 10 writers + 10 readers concurrently.
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := Key("concurrent", n)
			if err := c.Save("concurrent", key, fmt.Sprintf("value-%d", n)); err != nil {
				errs <- err
			}
		}(i)
	}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := Key("concurrent", n%5)
			var v string
			_ = c.Load("concurrent", key, &v) // may not exist yet — that's fine
		}(i)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("concurrent error: %v", err)
	}
}

func TestClear(t *testing.T) {
	dir := t.TempDir()
	c, _ := New(dir)

	for i := 0; i < 5; i++ {
		_ = c.Save("clear", Key("clear", i), i)
	}
	entries, _ := c.List()
	if len(entries) != 5 {
		t.Fatalf("expected 5 entries, got %d", len(entries))
	}

	if err := c.Clear(); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}
	entries, _ = c.List()
	if len(entries) != 0 {
		t.Errorf("expected 0 entries after Clear, got %d", len(entries))
	}
}

func TestEntryMetadata(t *testing.T) {
	dir := t.TempDir()
	c, _ := New(dir)

	before := time.Now().UTC().Add(-time.Second)
	key := Key("meta")
	_ = c.Save("meta", key, "hello")

	var v string
	if err := c.Load("meta", key, &v); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	entries, _ := c.List()
	for _, e := range entries {
		if e.Key == key && e.Step == "meta" {
			if e.CreatedAt.Before(before) {
				t.Error("CreatedAt is too old")
			}
			if e.Checksum == "" {
				t.Error("Checksum should not be empty")
			}
			return
		}
	}
	t.Error("entry not found in List()")
}
