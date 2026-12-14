package search

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/katalystng/okf-go/bundle"
	"github.com/katalystng/okf-go/scan"
)

func load(t *testing.T, files map[string]string) *Index {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := bundle.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return New(b)
}

func ids(hits []Hit) []string {
	var out []string
	for _, h := range hits {
		out = append(out, h.ID)
	}
	return out
}

var corpus = map[string]string{
	"index.md":       "---\nokf_version: \"0.3\"\n---\n",
	"net/vlans.md":   "---\ntype: Spec\ntitle: VLAN plan\ndescription: How tenants get VLANs.\ntags: [network]\n---\nEach tenant takes one VLAN from the pool.\n",
	"net/routing.md": "---\ntype: Spec\ntitle: Routing\ndescription: BGP between the leafs.\nstatus: deprecated\n---\nThe fabric runs BGP. A tenant VLAN maps to a VNI. See [the guide](https://example.com/storage-guide).\n",
	"ops/runbook.md": "---\ntype: Runbook\ntitle: Upgrades\n---\nUpgrade one host at a time. Check the `stale_after` date first.\n\n[ref]: https://example.com/hidden-word\n",
	"ops/stale.md":   "---\ntype: Runbook\ntitle: Old notes\nstale_after: \"2020-01-01\"\n---\nNotes on upgrades that are stale after the move.\n",
	"README.md":      "No frontmatter, so no concept: VLAN VLAN VLAN.\n",
}

func TestSearchRanksTitleAboveBody(t *testing.T) {
	idx := load(t, corpus)
	got := ids(idx.Search("vlan", Options{Now: time.Now()}))
	if want := []string{"net/vlans", "net/routing"}; !slices.Equal(got, want) {
		t.Errorf("vlan: %v, want %v", got, want)
	}
}

func TestSearchMatchesPlurals(t *testing.T) {
	idx := load(t, corpus)
	if got := ids(idx.Search("upgrades", Options{Now: time.Now()})); !slices.Equal(got, []string{"ops/runbook", "ops/stale"}) {
		t.Errorf("upgrades: %v", got)
	}
	if got := ids(idx.Search("tenants", Options{Now: time.Now()})); len(got) != 2 {
		t.Errorf("tenants: %v, want both specs", got)
	}
}

func TestSearchRequiresPhrases(t *testing.T) {
	idx := load(t, corpus)
	// The phrase matches across the underscore of stale_after, and the second note holds it in words.
	got := ids(idx.Search(`"stale after"`, Options{Now: time.Now()}))
	if want := []string{"ops/runbook", "ops/stale"}; !slices.Equal(slices.Sorted(slices.Values(got)), want) {
		t.Errorf(`"stale after": %v, want %v`, got, want)
	}
	if got := idx.Search(`upgrade "no such words"`, Options{Now: time.Now()}); len(got) != 0 {
		t.Errorf("an absent phrase matched %v", ids(got))
	}
}

func TestSearchSkipsLinkDestinations(t *testing.T) {
	idx := load(t, corpus)
	for _, q := range []string{"storage", "hidden"} {
		if got := idx.Search(q, Options{Now: time.Now()}); len(got) != 0 {
			t.Errorf("%s matched %v, a word only in a URL", q, ids(got))
		}
	}
	if got := ids(idx.Search("guide", Options{Now: time.Now()})); !slices.Equal(got, []string{"net/routing"}) {
		t.Errorf("guide, a link's text: %v", got)
	}
}

func TestSearchFiltersAndLimits(t *testing.T) {
	idx := load(t, corpus)
	if got := ids(idx.Search("vlan", Options{Filter: scan.Filter{Current: true}, Now: time.Now()})); !slices.Equal(got, []string{"net/vlans"}) {
		t.Errorf("current: %v", got)
	}
	if got := ids(idx.Search("upgrades", Options{Filter: scan.Filter{Stale: true}, Now: time.Now()})); !slices.Equal(got, []string{"ops/stale"}) {
		t.Errorf("stale: %v", got)
	}
	if got := idx.Search("vlan", Options{Limit: 1, Now: time.Now()}); len(got) != 1 {
		t.Errorf("limit 1: %v", ids(got))
	}
	if got := idx.Search("  ", Options{Now: time.Now()}); len(got) != 0 {
		t.Errorf("an empty query matched %v", ids(got))
	}
}

func TestSearchDescribesHits(t *testing.T) {
	idx := load(t, corpus)
	hits := idx.Search("bgp vni", Options{Now: time.Now()})
	if len(hits) != 1 {
		t.Fatalf("hits: %v", ids(hits))
	}
	h := hits[0]
	if h.Status != "deprecated" || !slices.Equal(h.Matched, []string{"description", "body"}) {
		t.Errorf("hit = %+v", h)
	}
	if !strings.Contains(h.Snippet, "BGP") || !strings.Contains(h.Snippet, "VNI") {
		t.Errorf("snippet %q holds no query term", h.Snippet)
	}
}

func TestStemMatchesPluralsToSingulars(t *testing.T) {
	for plural, singular := range map[string]string{
		"indexes": "index", "matches": "match", "boxes": "box", "entries": "entry", "specs": "spec",
		"policies": "policy", "uses": "use", "classes": "class", "statuses": "status",
	} {
		if p, s := stem(plural), stem(singular); p != s {
			t.Errorf("stem(%q) = %q, but stem(%q) = %q", plural, p, singular, s)
		}
	}
}

func TestPlainText(t *testing.T) {
	md := "# Title\n\nSee [the guide](https://x.example/a) and ![a diagram](d.png).\n> A **bold** `code_id` | cell |\n\n[ref]: https://x.example/b\n[^note]: A footnote stays.\n"
	want := "Title See the guide and a diagram. A bold `code_id` cell [^note]: A footnote stays."
	if got := plainText(md); got != want {
		t.Errorf("plainText:\n%q\nwant\n%q", got, want)
	}
}
