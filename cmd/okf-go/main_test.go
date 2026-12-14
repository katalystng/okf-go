package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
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

func TestSearchRanksAndFilters(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"search", "-json", "-limit", "1", "../../testdata/bundle", "the", "engine"}, &buf, &buf); err != nil {
		t.Fatal(err)
	}
	var hits []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &hits); err != nil {
		t.Fatalf("output is no JSON array: %v\n%s", err, buf.String())
	}
	if len(hits) != 1 || hits[0]["id"] != "product/engine" {
		t.Errorf("hits = %v, want product/engine first", hits)
	}
	if err := run([]string{"search", "../../testdata/bundle"}, &buf, &buf); err == nil {
		t.Error("search without a query ran")
	}
}

func TestFindBundleWalksUpToTheRepositoryRoot(t *testing.T) {
	repo := t.TempDir()
	for _, d := range []string{".git", "docs", "cmd/tool"} {
		if err := os.MkdirAll(filepath.Join(repo, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got, ok := findBundle(filepath.Join(repo, "cmd/tool"), "docs"); !ok || got != filepath.Join(repo, "docs") {
		t.Errorf("from a subdirectory: %q, %v", got, ok)
	}
	if _, ok := findBundle(filepath.Join(repo, "cmd/tool"), "nowhere"); ok {
		t.Error("found a bundle that does not exist")
	}
	// The walk stops at the repository root: a docs folder above it is another repository's.
	outer := t.TempDir()
	inner := filepath.Join(outer, "repo")
	for _, d := range []string{"docs", "repo/.git", "repo/src"} {
		if err := os.MkdirAll(filepath.Join(outer, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got, ok := findBundle(filepath.Join(inner, "src"), "docs"); ok {
		t.Errorf("walked past the repository root to %q", got)
	}
}

func TestMCPNamesTheWorkingDirectoryOfAMissingBundle(t *testing.T) {
	var buf bytes.Buffer
	err := run([]string{"mcp", "no-such-docs"}, &buf, &buf)
	if err == nil || !strings.Contains(err.Error(), "working directory") {
		t.Errorf("mcp no-such-docs = %v", err)
	}
}

func TestScanRejectsABadClock(t *testing.T) {
	var buf bytes.Buffer
	err := run([]string{"scan", "-now", "tomorrow", "../../testdata/bundle"}, &buf, &buf)
	if err == nil || errors.Is(err, errFailed) {
		t.Fatalf("scan -now tomorrow = %v, want a usage error", err)
	}
}
