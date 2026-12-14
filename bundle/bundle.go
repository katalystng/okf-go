// Package bundle reads an Open Knowledge Format (OKF) v0.3 bundle: its concept documents, its index
// files, and its log files, with the links and path fields between them.
package bundle

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// IndexName and LogName are the reserved filenames of OKF v0.3 section 3.1.
const (
	IndexName = "index.md"
	LogName   = "log.md"
)

// Bundle is a bundle read from disk. Paths in it are bundle-relative and slash-separated.
type Bundle struct {
	// Root is the bundle's directory on disk.
	Root string
	// Version is the okf_version the bundle-root index.md declares, or "" when it declares none.
	Version string
	// Concepts holds each concept document, sorted by ID.
	Concepts []*Concept
	// Indexes holds each index.md, sorted by path.
	Indexes []*Document
	// Logs holds each log.md, sorted by path.
	Logs []*Document
	// Invalid holds each Markdown file whose frontmatter failed to parse, sorted by path.
	Invalid []*Document
	// NonConcepts holds each Markdown file that has no frontmatter or no type, such as a README.md,
	// sorted by path. Per OKF v0.3 section 3.2 it is not a concept.
	NonConcepts []*Document
}

// Document is one markdown file of a bundle.
type Document struct {
	// Path is the file's bundle-relative path, such as spec/claims.md.
	Path string
	// Frontmatter is the parsed frontmatter, or nil when the file has none.
	Frontmatter map[string]any
	// HasFrontmatter reports whether the file opens with a frontmatter block.
	HasFrontmatter bool
	// Body is the markdown after the frontmatter.
	Body string
	// BodyLine is the 0-based file line the body starts on.
	BodyLine int
	// Links holds each markdown link in the body, in order.
	Links []Link
	// Err holds the reason the frontmatter failed to parse.
	Err error
}

// Concept is a concept document: a Markdown file other than a reserved filename, whose frontmatter
// has a non-empty type (OKF v0.3 section 3.2).
type Concept struct {
	Document
	// ID is the path without its .md suffix, such as spec/claims.
	ID string
}

// Link is a markdown link in a document's body.
type Link struct {
	// Text is the link's text.
	Text string
	// Target is the link's destination as written, fragment included.
	Target string
	// Line is the 1-based line of the link in the file.
	Line int
}

// External reports whether the link names a URL, or a fragment alone.
func (l Link) External() bool {
	return strings.HasPrefix(l.Target, "#") || IsURL(l.Target)
}

// IsURL reports whether a link target or path field value is a URL: it has a scheme, or it is a
// network-path reference that starts with //. Per OKF v0.3 section 6 it resolves outside the bundle.
func IsURL(v string) bool {
	return schemeRE.MatchString(v) || strings.HasPrefix(v, "//")
}

var (
	// linkRE matches an inline markdown link and captures its text and destination.
	linkRE = regexp.MustCompile(`\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	// refDefRE matches a link reference definition, [label]: destination, and captures both. A
	// footnote definition, [^label]: text, is no link.
	refDefRE = regexp.MustCompile(`^ {0,3}\[([^\]^][^\]]*)\]:\s*<?([^\s>]+)>?`)
	schemeRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	fenceRE  = regexp.MustCompile("^\\s*(```|~~~)")
)

// Load reads the bundle rooted at root. A file whose frontmatter fails to parse lands in Invalid, and
// a file without frontmatter or type lands in NonConcepts. A symbolic link that leads out of the
// bundle is skipped, per OKF v0.3 section 3.2. An I/O failure returns an error.
func Load(root string) (*Bundle, error) {
	b := &Bundle{Root: root}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("read bundle %s: %w", root, err)
	}
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(p) != ".md" || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 && !linksInside(realRoot, p) {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		doc := Parse(filepath.ToSlash(rel), raw)
		switch path.Base(doc.Path) {
		case IndexName:
			b.Indexes = append(b.Indexes, doc)
		case LogName:
			b.Logs = append(b.Logs, doc)
		default:
			switch {
			case doc.Err != nil:
				b.Invalid = append(b.Invalid, doc)
			case !doc.HasFrontmatter || strings.TrimSpace(doc.String("type")) == "":
				b.NonConcepts = append(b.NonConcepts, doc)
			default:
				b.Concepts = append(b.Concepts, &Concept{Document: *doc, ID: strings.TrimSuffix(doc.Path, ".md")})
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read bundle %s: %w", root, err)
	}
	slices.SortFunc(b.Concepts, func(a, c *Concept) int { return strings.Compare(a.ID, c.ID) })
	for _, docs := range [][]*Document{b.Indexes, b.Logs, b.Invalid, b.NonConcepts} {
		slices.SortFunc(docs, func(a, c *Document) int { return strings.Compare(a.Path, c.Path) })
	}
	if idx := b.RootIndex(); idx != nil {
		b.Version = idx.String("okf_version")
	}
	return b, nil
}

// linksInside reports whether the symbolic link at p leads to a regular file inside the bundle whose
// resolved root is realRoot.
func linksInside(realRoot, p string) bool {
	target, err := filepath.EvalSymlinks(p)
	if err != nil {
		return false
	}
	if info, err := os.Stat(target); err != nil || !info.Mode().IsRegular() {
		return false
	}
	rel, err := filepath.Rel(realRoot, target)
	return err == nil && !Outside(filepath.ToSlash(rel))
}

// RootIndex returns the bundle-root index.md, or nil when the bundle has none.
func (b *Bundle) RootIndex() *Document {
	for _, d := range b.Indexes {
		if d.Path == IndexName {
			return d
		}
	}
	return nil
}

// Legacy reports whether the bundle declares okf_version 0.2 or earlier, or declares no version. OKF
// v0.3 section 12.1 lets a consumer read such a bundle with the v0.2 fallbacks.
func (b *Bundle) Legacy() bool {
	if b.Version == "" {
		return true
	}
	majorText, rest, ok := strings.Cut(b.Version, ".")
	if !ok {
		return false
	}
	minorText, _, _ := strings.Cut(rest, ".")
	major, err1 := strconv.Atoi(majorText)
	minor, err2 := strconv.Atoi(minorText)
	return err1 == nil && err2 == nil && major == 0 && minor <= 2
}

// Parse splits a markdown file into its frontmatter and body, per OKF v0.3 section 4. A file whose
// first line is --- opens a frontmatter block that ends at the next --- line.
func Parse(relPath string, raw []byte) *Document {
	doc := &Document{Path: relPath}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	bodyStart := 0
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		doc.HasFrontmatter = true
		end := -1
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				end = i
				break
			}
		}
		if end < 0 {
			doc.Err = errors.New("the frontmatter block has no closing --- line")
			doc.Body = text
			return doc
		}
		doc.Frontmatter, doc.Err = decodeFrontmatter(strings.Join(lines[1:end], "\n"))
		bodyStart = end + 1
	}
	doc.Body = strings.Join(lines[bodyStart:], "\n")
	doc.BodyLine = bodyStart
	doc.Links = extractLinks(lines, bodyStart)
	return doc
}

// decodeFrontmatter parses a frontmatter block as a YAML mapping. It decodes through yaml.Node, so a
// timestamp stays the text the author wrote, and a repeated key is an error.
func decodeFrontmatter(src string) (map[string]any, error) {
	var root yaml.Node
	dec := yaml.NewDecoder(bytes.NewBufferString(src))
	if err := dec.Decode(&root); err != nil {
		if errors.Is(err, io.EOF) {
			return map[string]any{}, nil
		}
		return nil, fmt.Errorf("the frontmatter is invalid YAML: %w", err)
	}
	if len(root.Content) == 0 {
		return map[string]any{}, nil
	}
	node := root.Content[0]
	if node.Kind != yaml.MappingNode {
		return nil, errors.New("the frontmatter is not a YAML mapping")
	}
	value, err := nodeValue(node)
	if err != nil {
		return nil, err
	}
	return value.(map[string]any), nil
}

// nodeValue converts a YAML node into plain Go values, keeping each scalar other than a bool, an
// int, a float, or null as its source text.
func nodeValue(n *yaml.Node) (any, error) {
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) == 0 {
			return nil, nil
		}
		return nodeValue(n.Content[0])
	case yaml.AliasNode:
		return nodeValue(n.Alias)
	case yaml.MappingNode:
		m := make(map[string]any, len(n.Content)/2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			key := n.Content[i].Value
			if _, dup := m[key]; dup {
				return nil, fmt.Errorf("the frontmatter repeats the key %q on line %d", key, n.Content[i].Line+1)
			}
			v, err := nodeValue(n.Content[i+1])
			if err != nil {
				return nil, err
			}
			m[key] = v
		}
		return m, nil
	case yaml.SequenceNode:
		s := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			v, err := nodeValue(c)
			if err != nil {
				return nil, err
			}
			s = append(s, v)
		}
		return s, nil
	default:
		switch n.Tag {
		case "!!bool", "!!int", "!!float", "!!null":
			var v any
			if err := n.Decode(&v); err != nil {
				return nil, err
			}
			return v, nil
		}
		return n.Value, nil
	}
}

// extractLinks finds the markdown links in the body: inline links, and the link reference definitions
// that reference-style links use (OKF v0.3 section 6.1). It skips fenced code blocks and inline code
// spans.
func extractLinks(lines []string, bodyStart int) []Link {
	var links []Link
	inFence := false
	for i := bodyStart; i < len(lines); i++ {
		line := lines[i]
		if fenceRE.MatchString(line) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if m := refDefRE.FindStringSubmatch(line); m != nil {
			links = append(links, Link{Text: m[1], Target: m[2], Line: i + 1})
			continue
		}
		for _, m := range linkRE.FindAllStringSubmatchIndex(line, -1) {
			if insideCodeSpan(line, m[0]) {
				continue
			}
			links = append(links, Link{Text: line[m[2]:m[3]], Target: line[m[4]:m[5]], Line: i + 1})
		}
	}
	return links
}

// insideCodeSpan reports whether position pos of line falls inside a backtick code span.
func insideCodeSpan(line string, pos int) bool {
	return strings.Count(line[:pos], "`")%2 == 1
}

// Resolve returns the bundle-relative path a link or path field in the document at docPath points
// at, per OKF v0.3 section 6: a target that starts with / resolves from the bundle root, and any other
// from the document's directory. The fragment and query are removed and the path is percent-decoded.
// The result can lie outside the bundle, as a path that Outside reports.
func Resolve(docPath, target string) string {
	target, _, _ = strings.Cut(target, "#")
	target, _, _ = strings.Cut(target, "?")
	if target == "" {
		return docPath
	}
	if decoded, err := url.PathUnescape(target); err == nil {
		target = decoded
	}
	if strings.HasPrefix(target, "/") {
		return path.Clean(strings.TrimPrefix(target, "/"))
	}
	return path.Clean(path.Join(path.Dir(docPath), target))
}

// Outside reports whether a path Resolve returned lies outside the bundle root. OKF v0.3 section 6
// makes such a value external: a consumer never reads it from the local file system.
func Outside(rel string) bool {
	return rel == ".." || strings.HasPrefix(rel, "../")
}

// Target is where a path field's value points.
type Target struct {
	// Path is the bundle-relative path, or "" for a URL or a value outside the bundle.
	Path string
	// Exists reports whether a file or folder is at Path.
	Exists bool
}

// ResolvePath resolves a path field's value in the document at docPath, per OKF v0.3 section 6. In a
// bundle that Legacy reports, a value without a leading / that names nothing beside its file resolves
// from the bundle root instead, per section 6.2.
func (b *Bundle) ResolvePath(docPath, value string) Target {
	if IsURL(value) {
		return Target{}
	}
	rel := Resolve(docPath, value)
	if Outside(rel) {
		return Target{}
	}
	if b.exists(rel) {
		return Target{Path: rel, Exists: true}
	}
	if b.Legacy() && !strings.HasPrefix(value, "/") {
		if alt := Resolve(docPath, "/"+value); !Outside(alt) && b.exists(alt) {
			return Target{Path: alt, Exists: true}
		}
	}
	return Target{Path: rel}
}

func (b *Bundle) exists(rel string) bool {
	_, err := os.Stat(filepath.Join(b.Root, filepath.FromSlash(rel)))
	return err == nil
}

// Concept returns the concept with the given ID, or nil.
func (b *Bundle) Concept(id string) *Concept {
	i, ok := slices.BinarySearchFunc(b.Concepts, id, func(c *Concept, id string) int { return strings.Compare(c.ID, id) })
	if !ok {
		return nil
	}
	return b.Concepts[i]
}

// String returns a frontmatter value as a string, or "" when it is absent or not a scalar.
func (d *Document) String(key string) string {
	return scalar(d.Frontmatter[key])
}

// Has reports whether the frontmatter holds key with a value other than a Blank one.
func (d *Document) Has(key string) bool {
	return !Blank(d.Frontmatter[key])
}

// Blank reports whether a frontmatter value counts as absent: null, an empty string, or an empty
// list, per OKF v0.3 section 11.2.
func Blank(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case []any:
		return len(v) == 0
	}
	return false
}

// scalar returns a value as a string, or "" when it is absent or not a scalar.
func scalar(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case nil, map[string]any, []any:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

// Field is one frontmatter value found under a key path, such as sources[2].resource.
type Field struct {
	Key   string
	Value string
}

// PathFields returns the path fields of OKF v0.3 section 6.2 that hold a value: resource,
// superseded_by, computation, executor.resource, attester.resource, and each sources[].resource that
// is a path. A sources resource that holds whitespace is a scope descriptor, such as "all queries in
// project X", since a path writes a space percent-encoded (section 6).
func (d *Document) PathFields() []Field {
	var fs []Field
	add := func(key string, v any) {
		if s := scalar(v); s != "" {
			fs = append(fs, Field{Key: key, Value: s})
		}
	}
	add("resource", d.Frontmatter["resource"])
	add("superseded_by", d.Frontmatter["superseded_by"])
	add("computation", d.Frontmatter["computation"])
	for _, key := range []string{"executor", "attester"} {
		if m, ok := d.Frontmatter[key].(map[string]any); ok {
			add(key+".resource", m["resource"])
		}
	}
	for i, s := range d.Maps("sources") {
		if r := scalar(s["resource"]); !strings.ContainsAny(r, " \t") {
			add(fmt.Sprintf("sources[%d].resource", i+1), r)
		}
	}
	return fs
}

// Timestamps returns the timestamp keys of OKF v0.3 section 5 that hold a value: generated.at,
// verified[].at, stale_after, sources[].last_modified, and the from and to of usage_window, at the
// top level and in a sources entry.
func (d *Document) Timestamps() []Field {
	var fs []Field
	add := func(key string, v any) {
		if s := scalar(v); s != "" {
			fs = append(fs, Field{Key: key, Value: s})
		}
	}
	window := func(prefix string, v any) {
		if m, ok := v.(map[string]any); ok {
			add(prefix+"usage_window.from", m["from"])
			add(prefix+"usage_window.to", m["to"])
		}
	}
	if g, ok := d.Frontmatter["generated"].(map[string]any); ok {
		add("generated.at", g["at"])
	}
	for i, e := range d.Maps("verified") {
		add(fmt.Sprintf("verified[%d].at", i+1), e["at"])
	}
	add("stale_after", d.Frontmatter["stale_after"])
	window("", d.Frontmatter["usage_window"])
	for i, s := range d.Maps("sources") {
		prefix := fmt.Sprintf("sources[%d].", i+1)
		add(prefix+"last_modified", s["last_modified"])
		window(prefix, s["usage_window"])
	}
	return fs
}

// Strings returns a frontmatter list of scalars, or a single scalar as a one-element list.
func (d *Document) Strings(key string) []string {
	switch v := d.Frontmatter[key].(type) {
	case []any:
		out := make([]string, 0, len(v))
		for _, e := range v {
			switch e.(type) {
			case map[string]any, []any, nil:
				continue
			}
			out = append(out, fmt.Sprint(e))
		}
		return out
	case nil, map[string]any:
		return nil
	default:
		if s := scalar(v); s != "" {
			return []string{s}
		}
		return nil
	}
}

// Maps returns a frontmatter value as a list of mappings. A single mapping counts as a one-element
// list, as OKF v0.3 sections 5.2 and 11.2 direct.
func (d *Document) Maps(key string) []map[string]any {
	switch v := d.Frontmatter[key].(type) {
	case map[string]any:
		return []map[string]any{v}
	case []any:
		var out []map[string]any
		for _, e := range v {
			if m, ok := e.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	}
	return nil
}
