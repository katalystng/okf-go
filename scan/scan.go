// Package scan lists the concepts of an OKF v0.3 bundle with the signals a reader weighs before
// opening one: type, trust tier, status, and freshness. It is the Go counterpart of the scan.py
// script in the upstream okf-consume skill, and it reads the signals through package bundle, so a
// listing agrees with check and viz.
package scan

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/katalystng/okf-go/bundle"
)

// The freshness of a concept, from its stale_after (OKF v0.3 section 5.5).
const (
	// FreshnessNone means the concept has no stale_after.
	FreshnessNone = "none"
	// FreshnessFresh means now is before stale_after.
	FreshnessFresh = "fresh"
	// FreshnessStale means now is at or after stale_after.
	FreshnessStale = "stale"
	// FreshnessMalformed means stale_after fails to parse, and so reads as stale.
	FreshnessMalformed = "malformed"
)

// Entry is one listed concept.
type Entry struct {
	ID          string   `json:"id"`
	Path        string   `json:"path"`
	Type        string   `json:"type"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Resource    string   `json:"resource,omitempty"`
	Status      string   `json:"status"`
	// Current reports whether the status is stable or draft (section 5.4).
	Current    bool   `json:"current"`
	TrustTier  string `json:"trust_tier"`
	Freshness  string `json:"freshness"`
	StaleAfter string `json:"stale_after,omitempty"`
	// SupersededBy is the superseded_by value as written.
	SupersededBy string `json:"superseded_by,omitempty"`
	// Replacement is the ID of the concept SupersededBy resolves to, on a deprecated concept.
	Replacement string `json:"replacement,omitempty"`
}

// Stale reports whether the entry reads as stale: past its stale_after, or with one that fails to
// parse.
func (e Entry) Stale() bool {
	return e.Freshness == FreshnessStale || e.Freshness == FreshnessMalformed
}

// Filter narrows a listing. Each set field must match, so the fields combine with AND.
type Filter struct {
	// Type keeps concepts of this type, matched case-insensitively.
	Type string
	// Tag keeps concepts with this tag, matched case-insensitively.
	Tag string
	// Grep keeps concepts whose ID, title, description, or tags hold this text, case-insensitively.
	Grep       string
	Current    bool
	Stale      bool
	Deprecated bool
	Unverified bool
}

// Run lists the bundle's concepts that match f, sorted by ID, with staleness measured at now.
func Run(b *bundle.Bundle, f Filter, now time.Time) []Entry {
	entries := []Entry{}
	for _, c := range b.Concepts {
		if e := Describe(b, c, now); f.Match(e) {
			entries = append(entries, e)
		}
	}
	return entries
}

// Describe returns the entry for one concept, with staleness measured at now.
func Describe(b *bundle.Bundle, c *bundle.Concept, now time.Time) Entry {
	e := Entry{
		ID:           c.ID,
		Path:         c.Path,
		Type:         c.String("type"),
		Title:        c.String("title"),
		Description:  c.String("description"),
		Tags:         c.Strings("tags"),
		Resource:     c.String("resource"),
		Status:       c.Status(),
		TrustTier:    c.TrustTier(),
		StaleAfter:   c.String("stale_after"),
		SupersededBy: c.String("superseded_by"),
	}
	if e.Tags == nil {
		e.Tags = []string{}
	}
	e.Current = e.Status == "stable" || e.Status == "draft"
	switch at, set, ok := c.StaleAfter(); {
	case !set:
		e.Freshness = FreshnessNone
	case !ok:
		e.Freshness = FreshnessMalformed
	case now.Before(at):
		e.Freshness = FreshnessFresh
	default:
		e.Freshness = FreshnessStale
	}
	if e.Status == "deprecated" && e.SupersededBy != "" {
		t := b.ResolvePath(c.Path, e.SupersededBy)
		if id := strings.TrimSuffix(t.Path, ".md"); t.Exists && id != t.Path && b.Concept(id) != nil {
			e.Replacement = id
		}
	}
	return e
}

// Match reports whether the entry passes every set field of the filter.
func (f Filter) Match(e Entry) bool {
	switch {
	case f.Type != "" && !strings.EqualFold(e.Type, f.Type):
		return false
	case f.Tag != "" && !slices.ContainsFunc(e.Tags, func(t string) bool { return strings.EqualFold(t, f.Tag) }):
		return false
	case f.Grep != "" && !strings.Contains(strings.ToLower(e.ID+"\n"+e.Title+"\n"+e.Description+"\n"+strings.Join(e.Tags, "\n")), strings.ToLower(f.Grep)):
		return false
	case f.Current && !e.Current:
		return false
	case f.Stale && !e.Stale():
		return false
	case f.Deprecated && e.Status != "deprecated":
		return false
	case f.Unverified && e.TrustTier != bundle.TierUnverified:
		return false
	}
	return true
}

// Write prints the entries as text: a line with the ID, type, and signals, then an indented line
// with the title and description.
func Write(w io.Writer, entries []Entry) {
	for _, e := range entries {
		signals := []string{e.TrustTier, e.Status}
		switch e.Freshness {
		case FreshnessFresh:
			signals = append(signals, "fresh until "+e.StaleAfter)
		case FreshnessStale:
			signals = append(signals, "stale since "+e.StaleAfter)
		case FreshnessMalformed:
			signals = append(signals, fmt.Sprintf("stale (malformed stale_after %q)", e.StaleAfter))
		}
		if e.Status == "deprecated" && e.SupersededBy != "" {
			by := e.Replacement
			if by == "" {
				by = e.SupersededBy
			}
			signals = append(signals, "superseded by "+by)
		}
		fmt.Fprintf(w, "%s  [%s]  %s\n", e.ID, e.Type, strings.Join(signals, ", "))
		text := e.Title
		if text == "" {
			text = e.ID
		}
		if e.Description != "" {
			text += ": " + e.Description
		}
		fmt.Fprintf(w, "    %s\n", text)
	}
}
