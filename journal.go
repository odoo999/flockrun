package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

// Entry is one JSON line written after a command finishes under the lock.
type Entry struct {
	Time          string   `json:"time"`
	Lock          string   `json:"lock"`
	Command       []string `json:"command"`
	ExitCode      int      `json:"exit_code"`
	DurationMS    int64    `json:"duration_ms"`
	Status        string   `json:"status"`
	PayloadDigest string   `json:"payload_sha256,omitempty"`
}

// newEntry builds a journal record from the finished run.
func newEntry(lockPath string, command []string, code int, elapsed time.Duration) Entry {
	status := "ok"
	if code != 0 {
		status = "failed"
	}
	return Entry{
		Time:       time.Now().UTC().Format(time.RFC3339),
		Lock:       lockPath,
		Command:    append([]string(nil), command...),
		ExitCode:   code,
		DurationMS: elapsed.Milliseconds(),
		Status:     status,
	}
}

// appendEntry writes one compact JSON object followed by a newline.
func appendEntry(path string, entry Entry) error {
	if path == "" {
		return errors.New("empty journal path")
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("encode entry: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open journal: %w", err)
	}
	defer file.Close()
	if _, err := file.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("write journal: %w", err)
	}
	return nil
}

// readEntries parses a JSON lines journal back into entries.
func readEntries(path string) ([]Entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil
	}
	lines := bytes.Split(trimmed, []byte("\n"))
	entries := make([]Entry, 0, len(lines))
	for i, line := range lines {
		var entry Entry
		if err := json.Unmarshal(line, &entry); err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// payloadDigest validates a JSON payload file and hashes its exact bytes.
func payloadDigest(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read payload: %w", err)
	}
	if !json.Valid(data) {
		return "", fmt.Errorf("payload %s is not valid JSON", path)
	}
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}
