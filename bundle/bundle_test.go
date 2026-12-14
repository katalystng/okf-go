package bundle

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestLoadSortsTheBundle(t *testing.T) {
	b, err := Load("../testdata/bundle")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, c := range b.Concepts {
		ids = append(ids, c.ID)
	}
	want := []string{"intent", "product/engine", "product/orphan", "spec/sessions"}
	if !slices.Equal(ids, want) {
		t.Errorf("concepts = %v, want %v", ids, want)
	}
	if len(b.Indexes) != 3 {
		t.Errorf("indexes = %d, want 3", len(b.Indexes))
	}
	if len(b.NonConcepts) != 1 || b.NonConcepts[0].Path != "product/README.md" {
		t.Errorf("non-concepts = %v, want product/README.md", b.NonConcepts)
	}
	if b.Version != "0.3" || b.Legacy() {
		t.Errorf("version = %q, legacy = %v; want 0.3, not legacy", b.Version, b.Legacy())
	}
}

func TestLoadSkipsSymlinksOutOfTheBundle(t *testing.T) {
	outside := t.TempDir()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.md"), []byte("---\ntype: T\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "inside.md"), []byte("---\ntype: T\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"out.md": filepath.Join(outside, "secret.md"), "in.md": "inside.md"} {
		if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
			t.Skip("symbolic links unavailable:", err)
		}
	}
	b, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, c := range b.Concepts {
		ids = append(ids, c.ID)
	}
	if want := []string{"in", "inside"}; !slices.Equal(ids, want) {
		t.Errorf("concepts = %v, want %v", ids, want)
	}
}

func TestLegacy(t *testing.T) {
	for v, want := range map[string]bool{"": true, "0.1": true, "0.2": true, "0.2.1": true, "0.3": false, "1.0": false, "x": false} {
		if got := (&Bundle{Version: v}).Legacy(); got != want {
			t.Errorf("Legacy(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestParseTime(t *testing.T) {
	for s, want := range map[string]string{
		"2026-06-30":                "2026-06-30T00:00:00Z",
		"2026-06-30T14:00:00Z":      "2026-06-30T14:00:00Z",
		"2026-06-30t14:00:00z":      "2026-06-30T14:00:00Z",
		"2026-06-30T14:00:00.5Z":    "2026-06-30T14:00:00.5Z",
		"2026-06-30T14:00:00+02:00": "2026-06-30T12:00:00Z",
		"2026-06-30T14:00:00":       "",
		"2026-06-30 14:00":          "",
		"June 30":                   "",
	} {
		got := ""
		if at, ok := ParseTime(s); ok {
			got = at.UTC().Format(time.RFC3339Nano)
		}
		if got != want {
			t.Errorf("ParseTime(%q) = %q, want %q", s, got, want)
		}
	}
}

func TestPathFieldsSkipScopeDescriptors(t *testing.T) {
	d := Parse("a.md", []byte("---\ntype: T\nresource: https://x.example/t\nsuperseded_by: /b.md\n"+
		"executor: { resource: /run.md }\nsources:\n  - resource: all queries in project X\n  - resource: c.md\n---\n"))
	var got []string
	for _, f := range d.PathFields() {
		got = append(got, f.Key+"="+f.Value)
	}
	want := []string{"resource=https://x.example/t", "superseded_by=/b.md", "executor.resource=/run.md", "sources[2].resource=c.md"}
	if !slices.Equal(got, want) {
		t.Errorf("path fields = %v, want %v", got, want)
	}
}

func TestBlankValues(t *testing.T) {
	d := Parse("a.md", []byte("---\ntype: T\ntags: \"\"\ngenerated: null\nverified: []\none: sales, orders\n---\n"))
	for _, key := range []string{"tags", "generated", "verified", "absent"} {
		if d.Has(key) {
			t.Errorf("Has(%q) = true, want false", key)
		}
	}
	if got := d.Strings("tags"); got != nil {
		t.Errorf("Strings(tags) = %q, want nil", got)
	}
	if got := d.Strings("one"); !slices.Equal(got, []string{"sales, orders"}) {
		t.Errorf("Strings(one) = %q, want one tag", got)
	}
}

func TestParseKeepsTimestampsAsWritten(t *testing.T) {
	d := Parse("a.md", []byte("---\ntype: T\nstale_after: 2026-01-01T00:00:00Z\ncount: 3\n---\nbody\n"))
	if d.Err != nil {
		t.Fatal(d.Err)
	}
	if got := d.Frontmatter["stale_after"]; got != "2026-01-01T00:00:00Z" {
		t.Errorf("stale_after = %#v", got)
	}
	if got := d.Frontmatter["count"]; got != 3 {
		t.Errorf("count = %#v, want the int 3", got)
	}
	if d.BodyLine != 5 || d.Body != "body\n" {
		t.Errorf("body = %q at line %d", d.Body, d.BodyLine)
	}
}

func TestParseRejectsARepeatedKey(t *testing.T) {
	d := Parse("a.md", []byte("---\ntype: A\ntype: B\n---\n"))
	if d.Err == nil {
		t.Fatal("a repeated key parsed")
	}
}

func TestParseRejectsAnUnclosedBlock(t *testing.T) {
	if d := Parse("a.md", []byte("---\ntype: A\n")); d.Err == nil {
		t.Fatal("an unclosed block parsed")
	}
}

func TestLinksSkipCode(t *testing.T) {
	b, err := Load("../testdata/bundle")
	if err != nil {
		t.Fatal(err)
	}
	var targets []string
	for _, l := range b.Concept("spec/sessions").Links {
		targets = append(targets, l.Target)
	}
	want := []string{"../intent.md", "/intent.md#top", "missing.md", "https://example.com", "../../outside.md", "../intent.md"}
	if !slices.Equal(targets, want) {
		t.Errorf("links = %v, want %v", targets, want)
	}
}

func TestResolve(t *testing.T) {
	for _, tc := range []struct{ doc, target, want string }{
		{"spec/a.md", "../intent.md", "intent.md"},
		{"spec/a.md", "/intent.md#x", "intent.md"},
		{"spec/a.md", "b.md", "spec/b.md"},
		{"spec/a.md", "#x", "spec/a.md"},
		{"spec/a.md", "my%20concept.md?v=1", "spec/my concept.md"},
		{"spec/a.md", "../../x.md", "../x.md"},
		{"a.md", "/../x.md", "../x.md"},
	} {
		if got := Resolve(tc.doc, tc.target); got != tc.want {
			t.Errorf("Resolve(%q, %q) = %q, want %q", tc.doc, tc.target, got, tc.want)
		}
	}
	for rel, want := range map[string]bool{"../x.md": true, "..": true, "x.md": false, "..x.md": false} {
		if got := Outside(rel); got != want {
			t.Errorf("Outside(%q) = %v, want %v", rel, got, want)
		}
	}
	for v, want := range map[string]bool{"https://x": true, "//host/x": true, "/x.md": false, "x.md": false} {
		if got := IsURL(v); got != want {
			t.Errorf("IsURL(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestTrustTier(t *testing.T) {
	b, err := Load("../testdata/bundle")
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"intent":         TierHumanReviewed,
		"product/engine": TierMachineConfirmed,
		"spec/sessions":  TierUnverified,
	} {
		if got := b.Concept(id).TrustTier(); got != want {
			t.Errorf("%s tier = %s, want %s", id, got, want)
		}
	}
}
