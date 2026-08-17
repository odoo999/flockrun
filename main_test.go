package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	opts, err := parseArgs([]string{"/tmp/job.lock", "-wait", "2s", "-poll", "20ms", "--", "./job.sh", "-v"})
	if err != nil {
		t.Fatalf("parseArgs: %v", err)
	}
	if opts.lockPath != "/tmp/job.lock" {
		t.Fatalf("lock path = %q", opts.lockPath)
	}
	if opts.wait != 2*time.Second || opts.poll != 20*time.Millisecond {
		t.Fatalf("durations = %v/%v", opts.wait, opts.poll)
	}
	if len(opts.command) != 2 || opts.command[0] != "./job.sh" || opts.command[1] != "-v" {
		t.Fatalf("command = %v", opts.command)
	}
}

func TestParseArgsRejects(t *testing.T) {
	cases := [][]string{
		{},
		{"/tmp/job.lock"},
		{"/tmp/job.lock", "--"},
		{"/tmp/job.lock", "-wait", "soon", "--", "./job.sh"},
		{"/tmp/job.lock", "extra", "--", "./job.sh"},
	}
	for _, argv := range cases {
		if _, err := parseArgs(argv); err == nil {
			t.Fatalf("expected error for %v", argv)
		}
	}
}

func TestAcquireConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "job.lock")
	first, err := acquire(path, 0, time.Millisecond)
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}
	if _, err := acquire(path, 0, time.Millisecond); !errors.Is(err, ErrLockTimeout) {
		t.Fatalf("second acquire err = %v", err)
	}
	if err := first.Release(); err != nil {
		t.Fatalf("release: %v", err)
	}
	again, err := acquire(path, time.Second, time.Millisecond)
	if err != nil {
		t.Fatalf("reacquire: %v", err)
	}
	if err := again.Release(); err != nil {
		t.Fatalf("reacquire release: %v", err)
	}
}

func TestJournalRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runs.jsonl")
	entry := newEntry("/tmp/job.lock", []string{"./job.sh"}, 0, 250*time.Millisecond)
	entry.PayloadDigest = "sha256:abc"
	if err := appendEntry(path, entry); err != nil {
		t.Fatalf("append ok entry: %v", err)
	}
	failed := newEntry("/tmp/job.lock", []string{"./job.sh"}, 7, time.Second)
	if err := appendEntry(path, failed); err != nil {
		t.Fatalf("append failed entry: %v", err)
	}
	entries, err := readEntries(path)
	if err != nil {
		t.Fatalf("readEntries: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %d", len(entries))
	}
	if entries[0].Status != "ok" || entries[0].PayloadDigest != "sha256:abc" {
		t.Fatalf("first entry = %+v", entries[0])
	}
	if entries[1].Status != "failed" || entries[1].ExitCode != 7 {
		t.Fatalf("second entry = %+v", entries[1])
	}
}

func TestPayloadDigest(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "payload.json")
	if err := os.WriteFile(good, []byte(`{"event":"push","id":42}`), 0o644); err != nil {
		t.Fatalf("write payload: %v", err)
	}
	digest, err := payloadDigest(good)
	if err != nil {
		t.Fatalf("payloadDigest: %v", err)
	}
	if len(digest) != len("sha256:")+64 {
		t.Fatalf("digest = %q", digest)
	}
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o644); err != nil {
		t.Fatalf("write bad payload: %v", err)
	}
	if _, err := payloadDigest(bad); err == nil {
		t.Fatal("expected error for invalid payload")
	}
}
