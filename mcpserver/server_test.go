package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// connect serves the bundle at root to an in-memory client session.
func connect(t *testing.T, root string) *mcp.ClientSession {
	t.Helper()
	s, err := New(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	serverT, clientT := mcp.NewInMemoryTransports()
	if _, err := s.Server().Connect(ctx, serverT, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

// call calls a tool and decodes its structured result into out. It returns the result's text when
// the call is a tool error.
func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, out any) string {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		return res.Content[0].(*mcp.TextContent).Text
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		t.Fatal(err)
	}
	return ""
}

func TestToolsAreReadOnly(t *testing.T) {
	cs := connect(t, "../testdata/bundle")
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s is not marked read-only", tool.Name)
		}
	}
	if want := []string{"get", "scan", "search"}; !slices.Equal(slices.Sorted(slices.Values(names)), want) {
		t.Errorf("tools = %v, want %v", names, want)
	}
	if got := cs.InitializeResult().Instructions; !strings.Contains(got, `"Test bundle"`) || !strings.Contains(got, "4 concepts") {
		t.Errorf("instructions = %q", got)
	}
}

func TestSearchAndGet(t *testing.T) {
	cs := connect(t, "../testdata/bundle")
	var found SearchResult
	call(t, cs, "search", map[string]any{"query": "engine"}, &found)
	if len(found.Hits) == 0 || found.Hits[0].ID != "product/engine" {
		t.Fatalf("search engine: %+v", found.Hits)
	}

	var c Concept
	if msg := call(t, cs, "get", map[string]any{"id": "/spec/sessions.md"}, &c); msg != "" {
		t.Fatal(msg)
	}
	if c.ID != "spec/sessions" || c.Status != "draft" || !strings.Contains(c.Body, "# Sessions") {
		t.Errorf("get = %+v", c.Entry)
	}
	if len(c.LinksTo) != 1 || c.LinksTo[0].ID != "intent" || c.LinksTo[0].Kind != "link" {
		t.Errorf("links_to = %+v", c.LinksTo)
	}
	if len(c.LinkedFrom) != 1 || c.LinkedFrom[0].ID != "product/engine" {
		t.Errorf("linked_from = %+v", c.LinkedFrom)
	}
}

func TestGetNamesTheClosestIDs(t *testing.T) {
	cs := connect(t, "../testdata/bundle")
	msg := call(t, cs, "get", map[string]any{"id": "spec/session"}, &Concept{})
	if !strings.Contains(msg, `no concept has the ID "spec/session"`) || !strings.Contains(msg, "spec/sessions") {
		t.Errorf("error = %q", msg)
	}
}

func TestScanReloadsWhenFilesChange(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		if err := os.WriteFile(filepath.Join(root, rel), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.md", "---\nokf_version: \"0.3\"\n---\n")
	write("a.md", "---\ntype: T\n---\nAlpha.\n")
	cs := connect(t, root)

	var listed ScanResult
	call(t, cs, "scan", map[string]any{}, &listed)
	if listed.Total != 1 {
		t.Fatalf("total = %d, want 1", listed.Total)
	}
	write("b.md", "---\ntype: T\n---\nBravo.\n")
	call(t, cs, "scan", map[string]any{}, &listed)
	if listed.Total != 2 {
		t.Errorf("after adding b.md, total = %d, want 2", listed.Total)
	}
	write("a.md", "---\ntype: T\n---\nAlpha, now about charlie.\n")
	if err := os.Chtimes(filepath.Join(root, "a.md"), time.Now(), time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	var found SearchResult
	call(t, cs, "search", map[string]any{"query": "charlie"}, &found)
	if len(found.Hits) != 1 || found.Hits[0].ID != "a" {
		t.Errorf("after editing a.md, search charlie = %+v", found.Hits)
	}
}
