package scan

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/katalystng/okf-go/bundle"
)

func load(t *testing.T) *bundle.Bundle {
	t.Helper()
	b, err := bundle.Load("../testdata/bundle")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func ids(entries []Entry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, e.ID)
	}
	return out
}

func TestRunFilters(t *testing.T) {
	b := load(t)
	before := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	after := time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
	all := []string{"intent", "product/engine", "product/orphan", "spec/sessions"}
	for _, tc := range []struct {
		name string
		f    Filter
		now  time.Time
		want []string
	}{
		{"none", Filter{}, after, all},
		{"type", Filter{Type: "specification"}, after, []string{"spec/sessions"}},
		{"grep title", Filter{Grep: "ORPHAN"}, after, []string{"product/orphan"}},
		{"grep description", Filter{Grep: "the engine"}, after, []string{"product/engine"}},
		{"current", Filter{Current: true}, after, []string{"intent", "product/engine", "spec/sessions"}},
		{"stale after", Filter{Stale: true}, after, []string{"spec/sessions"}},
		{"stale before", Filter{Stale: true}, before, nil},
		{"deprecated", Filter{Deprecated: true}, after, []string{"product/orphan"}},
		{"unverified", Filter{Unverified: true}, after, []string{"product/orphan", "spec/sessions"}},
		{"and", Filter{Unverified: true, Current: true}, after, []string{"spec/sessions"}},
	} {
		if got := ids(Run(b, tc.f, tc.now)); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// one returns a bundle holding a single concept x with the given frontmatter.
func one(t *testing.T, frontmatter string) *bundle.Bundle {
	t.Helper()
	doc := bundle.Parse("x.md", []byte("---\ntype: T\n"+frontmatter+"---\n"))
	return &bundle.Bundle{Root: t.TempDir(), Concepts: []*bundle.Concept{{Document: *doc, ID: "x"}}}
}

func TestRunFiltersByTag(t *testing.T) {
	for tags, want := range map[string]int{
		"[Sales, orders]": 1,
		// A scalar tags value is one tag, never split at commas (OKF v0.3 section 11.2).
		"sales, orders": 0,
	} {
		if got := len(Run(one(t, "tags: "+tags+"\n"), Filter{Tag: "sales"}, time.Now())); got != want {
			t.Errorf("tags: %s: %d matches, want %d", tags, got, want)
		}
	}
}

func TestRunDescribesSignals(t *testing.T) {
	b := load(t)
	got := map[string]Entry{}
	for _, e := range Run(b, Filter{}, time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)) {
		got[e.ID] = e
	}
	if e := got["product/engine"]; e.TrustTier != bundle.TierMachineConfirmed || e.Freshness != FreshnessNone {
		t.Errorf("product/engine = %+v", e)
	}
	if e := got["spec/sessions"]; e.Freshness != FreshnessStale || e.Status != "draft" || !e.Current {
		t.Errorf("spec/sessions = %+v", e)
	}
	if e := got["product/orphan"]; e.Replacement != "product/engine" || e.Current {
		t.Errorf("product/orphan = %+v", e)
	}
}

func TestRunReadsAMalformedStaleAfterAsStale(t *testing.T) {
	entries := Run(one(t, "stale_after: next spring\n"), Filter{Stale: true}, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))
	if len(entries) != 1 || entries[0].Freshness != FreshnessMalformed {
		t.Errorf("entries = %+v, want one malformed", entries)
	}
	var buf bytes.Buffer
	Write(&buf, entries)
	if want := "x  [T]  unverified, stable, stale (malformed stale_after \"next spring\")\n    x\n"; buf.String() != want {
		t.Errorf("text = %q, want %q", buf.String(), want)
	}
}
