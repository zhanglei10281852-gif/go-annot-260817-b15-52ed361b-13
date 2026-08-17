package cache_test

import (
	"errors"
	"testing"
	"time"

	"goldcalc/internal/cache"
)

func TestMissingEntryRemainsClassifiable(t *testing.T) {
	c, err := cache.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	err = c.Load("missing", "not-present", new(string))
	if !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("Load error = %v, want cache.ErrNotFound", err)
	}
}

func TestSaveMarshalFailureDoesNotPoisonCache(t *testing.T) {
	c, err := cache.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Save("bad", "value", make(chan int)); err == nil {
		t.Fatal("expected an error for an unsupported JSON value")
	}

	done := make(chan error, 1)
	go func() {
		done <- c.Save("good", "value", "ok")
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("follow-up Save failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("follow-up Save did not complete")
	}

	var got string
	if err := c.Load("good", "value", &got); err != nil {
		t.Fatalf("follow-up Load failed: %v", err)
	}
	if got != "ok" {
		t.Fatalf("loaded value = %q, want ok", got)
	}
}
