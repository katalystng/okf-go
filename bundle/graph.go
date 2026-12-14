package bundle

import "strings"

// The kinds of an Edge.
const (
	// EdgeLink is a Markdown link from one concept to another (OKF v0.3 section 6.1).
	EdgeLink = "link"
	// EdgeSource is a sources entry whose resource names a concept.
	EdgeSource = "source"
	// EdgePath is any other path field that names a concept, such as superseded_by.
	EdgePath = "path"
)

// Edge is a directed edge of the bundle graph of OKF v0.3 section 6.4, between two concepts.
type Edge struct {
	From string
	To   string
	Kind string
}

// Edges returns the bundle graph: an edge for each link and each path field from a concept to
// another concept, in concept order. A pair of concepts takes one edge, of the kind found first;
// links come before path fields.
func (b *Bundle) Edges() []Edge {
	var edges []Edge
	seen := map[[2]string]bool{}
	add := func(from, to, kind string) {
		if to == "" || to == from || seen[[2]string{from, to}] {
			return
		}
		seen[[2]string{from, to}] = true
		edges = append(edges, Edge{From: from, To: to, Kind: kind})
	}
	for _, c := range b.Concepts {
		for _, l := range c.Links {
			if l.External() {
				continue
			}
			add(c.ID, b.conceptAt(Resolve(c.Path, l.Target)), EdgeLink)
		}
		for _, f := range c.PathFields() {
			kind := EdgePath
			if strings.HasPrefix(f.Key, "sources[") {
				kind = EdgeSource
			}
			add(c.ID, b.ResolveConcept(c.Path, f.Value), kind)
		}
	}
	return edges
}

// ResolveConcept returns the ID of the concept a path field's value in the document at docPath
// resolves to, or "" when it names no concept.
func (b *Bundle) ResolveConcept(docPath, value string) string {
	t := b.ResolvePath(docPath, value)
	if !t.Exists {
		return ""
	}
	return b.conceptAt(t.Path)
}

// conceptAt returns the ID of the concept at a bundle-relative path, or "".
func (b *Bundle) conceptAt(rel string) string {
	if Outside(rel) || !strings.HasSuffix(rel, ".md") {
		return ""
	}
	id := strings.TrimSuffix(rel, ".md")
	if b.Concept(id) == nil {
		return ""
	}
	return id
}
