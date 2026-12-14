// Package mcpserver serves one OKF v0.3 bundle over the Model Context Protocol, so an agent finds and
// reads a repository's docs through three tools: scan lists concepts, search ranks them for a query,
// and get reads one with its links and backlinks. The server reads the bundle and writes nothing.
package mcpserver

import (
	"context"
	"fmt"
	"hash/fnv"
	"io/fs"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/katalystng/okf-go/bundle"
	"github.com/katalystng/okf-go/scan"
	"github.com/katalystng/okf-go/search"
)

// Run serves the bundle at root over stdin and stdout until the client disconnects.
func Run(ctx context.Context, root, version string) error {
	s, err := New(root, version)
	if err != nil {
		return err
	}
	return s.Server().Run(ctx, &mcp.StdioTransport{})
}

// Bundle holds the loaded bundle, its search index, and its backlinks, and reloads them when the
// bundle's files change.
type Bundle struct {
	root    string
	version string

	mu          sync.Mutex
	fingerprint uint64
	bundle      *bundle.Bundle
	index       *search.Index
	backlinks   map[string][]bundle.Edge
	links       map[string][]bundle.Edge
}

// New loads the bundle at root.
func New(root, version string) (*Bundle, error) {
	s := &Bundle{root: root, version: version}
	if _, err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// load returns the current bundle, reloading it when the size or modification time of any of its
// Markdown files changed since the last load, or a file came or went.
func (s *Bundle) load() (*bundle.Bundle, error) {
	fp, err := fingerprint(s.root)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bundle != nil && fp == s.fingerprint {
		return s.bundle, nil
	}
	b, err := bundle.Load(s.root)
	if err != nil {
		return nil, err
	}
	s.fingerprint, s.bundle, s.index = fp, b, search.New(b)
	s.links, s.backlinks = map[string][]bundle.Edge{}, map[string][]bundle.Edge{}
	for _, e := range b.Edges() {
		s.links[e.From] = append(s.links[e.From], e)
		s.backlinks[e.To] = append(s.backlinks[e.To], e)
	}
	return b, nil
}

// fingerprint hashes the path, size, and modification time of each Markdown file of the bundle,
// skipping the folders and files that start with a dot, as bundle.Load does.
func fingerprint(root string) (uint64, error) {
	h := fnv.New64a()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(d.Name(), ".") && p != root {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || filepath.Ext(p) != ".md" {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%s\x00%d\x00%d\n", p, info.Size(), info.ModTime().UnixNano())
		return nil
	})
	return h.Sum64(), err
}

// Server returns the MCP server with the three tools.
func (s *Bundle) Server() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "okf-go", Version: s.version},
		&mcp.ServerOptions{Instructions: s.instructions()})
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(bool)}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "search",
		Description: "Rank the bundle's concepts for a query, best first, with a snippet of the matching text. Terms match case-insensitively and plurals match singulars; a quoted phrase must appear as written. Use it to find the docs that answer a question, then read a hit with get.",
		Annotations: readOnly,
	}, s.search)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get",
		Description: "Read one concept by ID: its frontmatter, Markdown body, trust tier, status, and freshness, the concepts it links to, and the concepts that link to it.",
		Annotations: readOnly,
	}, s.get)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "scan",
		Description: "List the bundle's concepts with type, trust tier, status, freshness, title, and description, narrowed by filters that combine with AND. Use it to survey the bundle or find drafts, stale, deprecated, or unverified concepts.",
		Annotations: readOnly,
	}, s.scan)
	return server
}

func (s *Bundle) instructions() string {
	b := s.bundle
	var sb strings.Builder
	sb.WriteString("This server reads one Open Knowledge Format (OKF) bundle: a repository's docs as Markdown concepts with YAML frontmatter")
	if idx := b.RootIndex(); idx != nil {
		if t := idx.String("title"); t != "" {
			fmt.Fprintf(&sb, ", titled %q", t)
		}
		if d := idx.String("description"); d != "" {
			fmt.Fprintf(&sb, ". The bundle describes itself: %s", strings.TrimSuffix(d, "."))
		}
	}
	fmt.Fprintf(&sb, ". It holds %d concepts. ", len(b.Concepts))
	sb.WriteString("Find docs with search, read one with get, and list or filter with scan. ")
	sb.WriteString("Each concept carries a trust tier (unverified, machine-confirmed, human-reviewed), a status (stable, draft, deprecated), and a freshness; prefer current, fresher, better-verified concepts when two disagree, and follow a deprecated concept to its replacement.")
	return sb.String()
}

// Filters are the scan filters as tool arguments.
type Filters struct {
	Type       string `json:"type,omitempty" jsonschema:"only concepts of this type, case-insensitive"`
	Tag        string `json:"tag,omitempty" jsonschema:"only concepts with this tag, case-insensitive"`
	Current    bool   `json:"current,omitempty" jsonschema:"only stable and draft concepts"`
	Stale      bool   `json:"stale,omitempty" jsonschema:"only stale concepts"`
	Deprecated bool   `json:"deprecated,omitempty" jsonschema:"only deprecated concepts"`
	Unverified bool   `json:"unverified,omitempty" jsonschema:"only unverified concepts"`
}

func (f Filters) filter() scan.Filter {
	return scan.Filter{Type: f.Type, Tag: f.Tag, Current: f.Current, Stale: f.Stale, Deprecated: f.Deprecated, Unverified: f.Unverified}
}

// SearchArgs are the arguments of the search tool.
type SearchArgs struct {
	Query string `json:"query" jsonschema:"the words to find; quote a phrase to require it as written"`
	Limit int    `json:"limit,omitempty" jsonschema:"the most hits to return, 10 by default"`
	Filters
}

// SearchResult is the result of the search tool.
type SearchResult struct {
	Hits []search.Hit `json:"hits"`
}

func (s *Bundle) search(_ context.Context, _ *mcp.CallToolRequest, args SearchArgs) (*mcp.CallToolResult, SearchResult, error) {
	if _, err := s.load(); err != nil {
		return nil, SearchResult{}, err
	}
	s.mu.Lock()
	idx := s.index
	s.mu.Unlock()
	hits := idx.Search(args.Query, search.Options{Filter: args.filter(), Limit: args.Limit, Now: time.Now()})
	return nil, SearchResult{Hits: hits}, nil
}

// ScanArgs are the arguments of the scan tool.
type ScanArgs struct {
	Grep string `json:"grep,omitempty" jsonschema:"only concepts whose ID, title, description, or tags hold this text"`
	Filters
}

// ScanResult is the result of the scan tool.
type ScanResult struct {
	Concepts []scan.Entry `json:"concepts"`
	Total    int          `json:"total" jsonschema:"the number of concepts in the bundle"`
}

func (s *Bundle) scan(_ context.Context, _ *mcp.CallToolRequest, args ScanArgs) (*mcp.CallToolResult, ScanResult, error) {
	b, err := s.load()
	if err != nil {
		return nil, ScanResult{}, err
	}
	f := args.filter()
	f.Grep = args.Grep
	return nil, ScanResult{Concepts: scan.Run(b, f, time.Now()), Total: len(b.Concepts)}, nil
}

// GetArgs are the arguments of the get tool.
type GetArgs struct {
	ID string `json:"id" jsonschema:"the concept ID, its path without .md, such as spec/check"`
}

// Ref names a related concept.
type Ref struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Kind is link, source, or path: how the relation is written.
	Kind string `json:"kind"`
}

// Concept is the result of the get tool.
type Concept struct {
	scan.Entry
	Frontmatter map[string]any `json:"frontmatter"`
	Body        string         `json:"body"`
	LinksTo     []Ref          `json:"links_to"`
	LinkedFrom  []Ref          `json:"linked_from"`
}

func (s *Bundle) get(_ context.Context, _ *mcp.CallToolRequest, args GetArgs) (*mcp.CallToolResult, Concept, error) {
	b, err := s.load()
	if err != nil {
		return nil, Concept{}, err
	}
	s.mu.Lock()
	idx, links, backlinks := s.index, s.links, s.backlinks
	s.mu.Unlock()
	id := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(args.ID), "/"), ".md")
	c := b.Concept(id)
	if c == nil {
		var near []string
		for _, h := range idx.Search(strings.NewReplacer("/", " ", "-", " ", "_", " ").Replace(id), search.Options{Limit: 5, Now: time.Now()}) {
			near = append(near, h.ID)
		}
		if len(near) == 0 {
			return nil, Concept{}, fmt.Errorf("no concept has the ID %q", id)
		}
		return nil, Concept{}, fmt.Errorf("no concept has the ID %q; the closest are %s", id, strings.Join(near, ", "))
	}
	ref := func(id, kind string) Ref {
		return Ref{ID: id, Title: b.Concept(id).String("title"), Kind: kind}
	}
	out := Concept{
		Entry:       scan.Describe(b, c, time.Now()),
		Frontmatter: c.Frontmatter,
		Body:        c.Body,
		LinksTo:     []Ref{},
		LinkedFrom:  []Ref{},
	}
	for _, e := range links[id] {
		out.LinksTo = append(out.LinksTo, ref(e.To, e.Kind))
	}
	for _, e := range backlinks[id] {
		out.LinkedFrom = append(out.LinkedFrom, ref(e.From, e.Kind))
	}
	return nil, out, nil
}
