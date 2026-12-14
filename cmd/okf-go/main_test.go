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

func TestFlagsFollowTheBundle(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"check", "../../testdata/bundle", "-skip-links", ""}, &buf, &buf); !errors.Is(err, errFailed) {
		t.Fatalf("check with a flag after the bundle = %v, want the check's failure", err)
	}
	buf.Reset()
	if err := run([]string{"scan", "../../testdata/bundle", "-deprecated", "-json"}, &buf, &buf); err != nil {
		t.Fatal(err)
	}
	var entries []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entries); err != nil || len(entries) != 1 {
		t.Errorf("scan with flags after the bundle = %v, %s", err, buf.String())
	}
	if err := run([]string{"scan", "../../testdata/bundle", "extra"}, &buf, &buf); err == nil || errors.Is(err, errFailed) {
		t.Errorf("scan with two positional arguments = %v, want a usage error", err)
	}
}

func TestSearchTakesFlagsAfterTheQuery(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"search", "../../testdata/bundle", "the", "engine", "-limit", "1", "-json"}, &buf, &buf); err != nil {
		t.Fatal(err)
	}
	var hits []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &hits); err != nil {
		t.Fatalf("output is no JSON array: %v\n%s", err, buf.String())
	}
	if len(hits) != 1 || hits[0]["id"] != "product/engine" {
		t.Errorf("hits = %v, want product/engine alone", hits)
	}
	// After --, a word that starts with a dash is a query word.
	buf.Reset()
	if err := run([]string{"search", "-json", "../../testdata/bundle", "--", "-engine", "-limit"}, &buf, &buf); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(buf.Bytes(), &hits); err != nil {
		t.Fatalf("output is no JSON array: %v\n%s", err, buf.String())
	}
	if len(hits) == 0 || hits[0]["id"] != "product/engine" {
		t.Errorf("hits for -- -engine = %v, want product/engine first", hits)
	}
}

func TestCommandHelpPrintsToStdout(t *testing.T) {
	for cmd, flagName := range map[string]string{"check": "-strict", "search": "-limit"} {
		var stdout, stderr bytes.Buffer
		if err := run([]string{cmd, "-h"}, &stdout, &stderr); err != nil {
			t.Errorf("%s -h = %v, want nil", cmd, err)
		}
		if out := stdout.String(); !strings.Contains(out, "okf-go "+cmd+" [") || !strings.Contains(out, flagName) {
			t.Errorf("%s -h stdout = %q, want its usage line and flags", cmd, out)
		}
		if stderr.Len() != 0 {
			t.Errorf("%s -h stderr = %q, want nothing", cmd, stderr.String())
		}
	}
	var stdout, stderr bytes.Buffer
	err := run([]string{"check", "-bogus", "../../testdata/bundle"}, &stdout, &stderr)
	if err == nil || errors.Is(err, errFailed) || !strings.Contains(err.Error(), "bogus") {
		t.Errorf("check -bogus = %v, want a usage error", err)
	}
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "-strict") {
		t.Errorf("check -bogus wrote stdout %q and stderr %q, want the usage on stderr", stdout.String(), stderr.String())
	}
}
