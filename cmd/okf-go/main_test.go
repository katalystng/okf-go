package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestVizCheckFailsUntilThePageIsWritten(t *testing.T) {
	out := filepath.Join(t.TempDir(), "viz.html")
	var buf bytes.Buffer
	args := []string{"viz", "-o", out, "-name", "t", "../../testdata/bundle"}
	if err := run(append([]string{"viz", "-check"}, args[1:]...), &buf, &buf); !errors.Is(err, errFailed) {
		t.Fatalf("check before write = %v, want a failure", err)
	}
	if err := run(args, &buf, &buf); err != nil {
		t.Fatal(err)
	}
	if err := run(append([]string{"viz", "-check"}, args[1:]...), &buf, &buf); err != nil {
		t.Fatalf("check after write = %v", err)
	}
	if err := os.WriteFile(out, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(append([]string{"viz", "-check"}, args[1:]...), &buf, &buf); !errors.Is(err, errFailed) {
		t.Fatalf("check of a stale page = %v, want a failure", err)
	}
}

func TestCheckFailsOnAnError(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"check", "../../testdata/bundle"}, &buf, &buf); !errors.Is(err, errFailed) {
		t.Fatalf("check = %v, want a failure for the log.md with frontmatter", err)
	}
}

func TestScanWritesJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"scan", "-json", "-deprecated", "../../testdata/bundle"}, &buf, &buf); err != nil {
		t.Fatal(err)
	}
	var entries []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entries); err != nil {
		t.Fatalf("output is no JSON array: %v\n%s", err, buf.String())
	}
	if len(entries) != 1 || entries[0]["id"] != "product/orphan" || entries[0]["replacement"] != "product/engine" {
		t.Errorf("entries = %v, want product/orphan replaced by product/engine", entries)
	}
}

func TestScanRejectsABadClock(t *testing.T) {
	var buf bytes.Buffer
	err := run([]string{"scan", "-now", "tomorrow", "../../testdata/bundle"}, &buf, &buf)
	if err == nil || errors.Is(err, errFailed) {
		t.Fatalf("scan -now tomorrow = %v, want a usage error", err)
	}
}
