// Package check checks an OKF v0.3 bundle. A conformance failure, per OKF v0.3 section 11.1, is an
// error: frontmatter that fails to parse as a YAML mapping, or a reserved file that departs from
// sections 8 and 9. A departure from the guidance the specification gives as SHOULD is a warning: a
// Markdown file that is no concept, a link or path field that resolves to nothing, an index that
// leaves a file out, or a malformed trust or lifecycle field. Fields a bundle adds of its own, such
// as attribution, are checked when they are present.
package check

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/katalystng/okf-go/bundle"
)

// Severity orders findings: an error fails conformance, and a warning departs from guidance.
type Severity int

const (
	Warning Severity = iota
	Error
)

func (s Severity) String() string {
	if s == Error {
		return "error"
	}
	return "warning"
}

// Finding is one problem in a bundle.
type Finding struct {
	Severity Severity
	// Path is the bundle-relative file the finding is about.
	Path string
	// Line is the 1-based line, or 0 for the file as a whole.
	Line    int
	Message string
}

func (f Finding) String() string {
	loc := f.Path
	if f.Line > 0 {
		loc = fmt.Sprintf("%s:%d", f.Path, f.Line)
	}
	return fmt.Sprintf("%s: %s: %s", loc, f.Severity, f.Message)
}

var (
	statuses    = []string{"draft", "stable", "deprecated"}
	derivations = []string{"original", "quoted", "paraphrased", "inferred", "revised"}
	logDateRE   = regexp.MustCompile(`^##\s+(.*)$`)
	isoDateRE   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	indexItemRE = regexp.MustCompile(`^\s*[*-]\s+\[[^\]]*\]\(([^)\s]+)\)\s*(?:-\s*(.*))?$`)
)

// DefaultSkipLinkTypes names the concept types whose links Run leaves unchecked. A verbatim copy of
// a third-party page keeps that page's links, which point into the source site, and the copy is never
// edited to fix them.
var DefaultSkipLinkTypes = []string{"External record"}

// Options tunes a check.
type Options struct {
	// SkipLinkTypes names the concept types whose links are not checked. An empty list checks every
	// link.
	SkipLinkTypes []string
}

// Run checks the bundle with the default options and returns its findings, sorted by path and line.
func Run(b *bundle.Bundle) []Finding {
	return RunWith(b, Options{SkipLinkTypes: DefaultSkipLinkTypes})
}

// RunWith checks the bundle with the given options and returns its findings, sorted by path and line.
func RunWith(b *bundle.Bundle, opts Options) []Finding {
	var fs []Finding
	add := func(sev Severity, p string, line int, format string, args ...any) {
		fs = append(fs, Finding{Severity: sev, Path: p, Line: line, Message: fmt.Sprintf(format, args...)})
	}

	for _, d := range b.Invalid {
		add(Error, d.Path, 0, "%v", d.Err)
	}
	for _, d := range b.NonConcepts {
		if d.HasFrontmatter {
			add(Warning, d.Path, 0, "the file is no concept: its frontmatter has no type")
		} else {
			add(Warning, d.Path, 0, "the file is no concept: it has no frontmatter")
		}
	}
	checkVersion(b, add)
	for _, c := range b.Concepts {
		checkConcept(b, c, add)
	}
	for _, d := range b.Indexes {
		checkIndex(b, d, add)
	}
	for _, d := range b.Logs {
		checkLog(d, add)
	}
	for _, d := range allDocs(b) {
		if d.HasFrontmatter && slices.Contains(opts.SkipLinkTypes, strings.TrimSpace(d.String("type"))) {
			continue
		}
		checkLinks(b, d, add)
	}

	slices.SortStableFunc(fs, func(a, c Finding) int {
		if a.Path != c.Path {
			return strings.Compare(a.Path, c.Path)
		}
		return a.Line - c.Line
	})
	return fs
}

type addFunc func(sev Severity, p string, line int, format string, args ...any)

// checkVersion checks that the bundle-root index.md declares okf_version as a quoted string, as OKF
// v0.3 sections 4 and 8.1 direct.
func checkVersion(b *bundle.Bundle, add addFunc) {
	root := b.RootIndex()
	if root == nil {
		add(Warning, bundle.IndexName, 0, "the bundle has no root index.md to declare okf_version")
		return
	}
	switch v := root.Frontmatter["okf_version"]; v.(type) {
	case string:
		if bundle.Blank(v) {
			add(Warning, root.Path, 0, "the root index.md declares no okf_version")
		}
	case nil:
		add(Warning, root.Path, 0, "the root index.md declares no okf_version")
	default:
		add(Warning, root.Path, 0, "okf_version %v is unquoted; quote it, as in okf_version: \"0.3\"", v)
	}
}

// checkConcept checks a concept's trust, lifecycle, provenance, and path fields against OKF v0.3
// section 5 and 6.2. A key holding a Blank value counts as absent (section 11.2).
func checkConcept(b *bundle.Bundle, c *bundle.Concept, add addFunc) {
	status := c.String("status")
	if status != "" && !slices.Contains(statuses, status) {
		add(Warning, c.Path, 0, "status %q is none of %s, so the concept reads as not current", status, strings.Join(statuses, ", "))
	}
	if c.Has("superseded_by") && status != "deprecated" {
		add(Warning, c.Path, 0, "superseded_by holds a value, and only a deprecated concept takes one")
	}
	for _, f := range c.Timestamps() {
		if _, ok := bundle.ParseTime(f.Value); !ok {
			add(Warning, c.Path, 0, "%s %q is neither an RFC 3339 date-time with an offset nor a date", f.Key, f.Value)
		}
	}
	if c.Has("generated") {
		m, isMap := c.Frontmatter["generated"].(map[string]any)
		if !isMap || bundle.Blank(m["by"]) {
			add(Warning, c.Path, 0, "generated holds no by")
		}
	}
	if c.Has("verified") {
		events := c.Maps("verified")
		if len(events) == 0 {
			add(Warning, c.Path, 0, "verified holds no { by, at } event")
		}
		for i, e := range events {
			if bundle.Blank(e["by"]) || bundle.Blank(e["at"]) {
				add(Warning, c.Path, 0, "verified event %d lacks by or at, so it is ignored", i+1)
			}
		}
	}
	for i, s := range c.Maps("sources") {
		if bundle.Blank(s["resource"]) {
			add(Warning, c.Path, 0, "source %d has no resource", i+1)
		}
	}
	for _, f := range c.PathFields() {
		if t := b.ResolvePath(c.Path, f.Value); t.Path != "" && !t.Exists {
			add(Warning, c.Path, 0, "%s %q names no file in the bundle", f.Key, f.Value)
		}
	}
	if a, ok := c.Frontmatter["attribution"]; ok {
		checkAttribution(c, a, add)
	}
}

// checkAttribution checks the attribution extension: a derivation, the authors whose words the text
// is, and the contributors whose ideas it draws on.
func checkAttribution(c *bundle.Concept, a any, add addFunc) {
	m, ok := a.(map[string]any)
	if !ok {
		add(Warning, c.Path, 0, "attribution is not a mapping")
		return
	}
	d := fmt.Sprint(m["derivation"])
	if !slices.Contains(derivations, d) {
		add(Warning, c.Path, 0, "attribution.derivation %q is none of %s", d, strings.Join(derivations, ", "))
	}
	if authors, ok := m["authors"].([]any); !ok || len(authors) == 0 {
		add(Warning, c.Path, 0, "attribution.authors lists no author")
	}
	if v, ok := m["contributors"]; ok {
		if _, ok := v.([]any); !ok {
			add(Warning, c.Path, 0, "attribution.contributors is not a list")
		}
	}
}

// checkIndex checks an index.md: frontmatter only at the bundle root, where it holds the bundle
// metadata, and an entry for each concept and subdirectory beside it, per OKF v0.3 section 8. A
// Markdown file that is no concept, such as a README.md, needs no entry.
func checkIndex(b *bundle.Bundle, d *bundle.Document, add addFunc) {
	dir := path.Dir(d.Path)
	if d.Err != nil {
		add(Error, d.Path, 0, "%v", d.Err)
	}
	if d.HasFrontmatter && dir != "." {
		add(Error, d.Path, 0, "an index.md below the bundle root holds no frontmatter")
	}
	nonConcept := map[string]bool{}
	for _, n := range b.NonConcepts {
		nonConcept[n.Path] = true
	}

	listed := map[string]string{}
	for i, line := range strings.Split(d.Body, "\n") {
		m := indexItemRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		target := bundle.Resolve(d.Path, m[1])
		listed[strings.TrimSuffix(target, "/")] = strings.TrimSpace(m[2])
		if c := b.Concept(strings.TrimSuffix(target, ".md")); c != nil && m[2] != "" {
			if desc := c.String("description"); desc != "" && strings.TrimSpace(m[2]) != desc {
				add(Warning, d.Path, lineOf(d, i), "the entry for %s differs from its description", c.Path)
			}
		}
	}

	entries, err := os.ReadDir(filepath.Join(b.Root, filepath.FromSlash(dir)))
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") || name == bundle.IndexName || name == bundle.LogName {
			continue
		}
		rel := path.Join(dir, name)
		if e.IsDir() {
			if !hasMarkdown(filepath.Join(b.Root, filepath.FromSlash(rel))) {
				continue
			}
			if _, ok := listed[rel]; !ok {
				if _, ok := listed[path.Join(rel, bundle.IndexName)]; !ok {
					add(Warning, d.Path, 0, "the index leaves out the folder %s/", name)
				}
			}
			continue
		}
		if path.Ext(name) == ".md" && !nonConcept[rel] {
			if _, ok := listed[rel]; !ok {
				add(Warning, d.Path, 0, "the index leaves out %s", name)
			}
		}
	}
}

// checkLog checks that a log.md has no frontmatter and that each date heading is YYYY-MM-DD, per OKF
// v0.3 section 9.
func checkLog(d *bundle.Document, add addFunc) {
	if d.HasFrontmatter {
		add(Error, d.Path, 0, "a log.md holds no frontmatter")
	}
	for i, line := range strings.Split(d.Body, "\n") {
		if m := logDateRE.FindStringSubmatch(line); m != nil && !isoDateRE.MatchString(strings.TrimSpace(m[1])) {
			add(Error, d.Path, lineOf(d, i), "the log heading %q is no YYYY-MM-DD date", strings.TrimSpace(m[1]))
		}
	}
}

// checkLinks reports each relative or bundle-relative link whose file is absent. OKF v0.3 section
// 6.1 has consumers accept a broken link, so it is a warning. A link that resolves outside the bundle
// root is external, and is never looked up on disk (section 6).
func checkLinks(b *bundle.Bundle, d *bundle.Document, add addFunc) {
	for _, l := range d.Links {
		if l.External() {
			continue
		}
		target := bundle.Resolve(d.Path, l.Target)
		if bundle.Outside(target) {
			continue
		}
		if !exists(b, target) {
			add(Warning, d.Path, l.Line, "the link to %s resolves to no file", l.Target)
		}
	}
}

func allDocs(b *bundle.Bundle) []*bundle.Document {
	var docs []*bundle.Document
	for _, c := range b.Concepts {
		docs = append(docs, &c.Document)
	}
	docs = append(docs, b.Indexes...)
	return append(docs, b.Logs...)
}

func exists(b *bundle.Bundle, rel string) bool {
	_, err := os.Stat(filepath.Join(b.Root, filepath.FromSlash(rel)))
	return err == nil
}

func hasMarkdown(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && filepath.Ext(p) == ".md" {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// lineOf turns a 0-based body line into a 1-based file line.
func lineOf(d *bundle.Document, bodyLine int) int {
	return d.BodyLine + bodyLine + 1
}
