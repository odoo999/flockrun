package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestReleaseTwice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.lock")
	lock, err := acquire(path, time.Second, time.Millisecond)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if lock.Path() != path {
		t.Fatalf("path = %q", lock.Path())
	}
	if err := lock.Release(); err != nil {
		t.Fatalf("release: %v", err)
	}
	if err := lock.Release(); err != nil {
		t.Fatalf("second release: %v", err)
	}
}

func TestPayloadDigestMissing(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.json")
	if _, err := payloadDigest(missing); err == nil {
		t.Fatal("expected error for missing payload")
	}
}
