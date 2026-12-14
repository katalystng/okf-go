package check

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/katalystng/okf-go/bundle"
)

func TestRunReportsEachProblem(t *testing.T) {
	b, err := bundle.Load("../testdata/bundle")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range Run(b) {
		got = append(got, f.String())
	}
	want := []string{
		"product/README.md: warning: the file is no concept: it has no frontmatter",
		"product/index.md: warning: the index leaves out orphan.md",
		"product/index.md:3: warning: the entry for product/engine.md differs from its description",
		"spec/log.md: error: a log.md holds no frontmatter",
		"spec/sessions.md: warning: superseded_by holds a value, and only a deprecated concept takes one",
		`spec/sessions.md: warning: verified[1].at "2026-10-01 10:00" is neither an RFC 3339 date-time with an offset nor a date`,
		`spec/sessions.md: warning: sources[2].resource "/nowhere.md" names no file in the bundle`,
		"spec/sessions.md:21: warning: the link to missing.md resolves to no file",
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings:\n%q\nwant:\n%q", got, want)
	}
}

// writeBundle writes files, keyed by bundle-relative path, into a new bundle and loads it.
func writeBundle(t *testing.T, files map[string]string) *bundle.Bundle {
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
	return b
}

func findings(b *bundle.Bundle) []string {
	var got []string
	for _, f := range Run(b) {
		got = append(got, f.String())
	}
	return got
}

func TestRunResolvesBarePathsFromTheRootInLegacyBundles(t *testing.T) {
	files := func(version string) map[string]string {
		return map[string]string{
			"index.md":      "---\nokf_version: \"" + version + "\"\n---\n\n* [A](a.md) - A.\n* [Spec](spec/index.md) - Specs.\n",
			"a.md":          "---\ntype: T\ndescription: A.\n---\n",
			"spec/index.md": "# Spec\n\n* [B](b.md) - B.\n",
			"spec/b.md":     "---\ntype: T\ndescription: B.\nsources:\n  - resource: a.md\n---\n",
		}
	}
	if got := findings(writeBundle(t, files("0.2"))); len(got) != 0 {
		t.Errorf("v0.2 bundle: findings %q, want none", got)
	}
	want := []string{`spec/b.md: warning: sources[1].resource "a.md" names no file in the bundle`}
	if got := findings(writeBundle(t, files("0.3"))); !slices.Equal(got, want) {
		t.Errorf("v0.3 bundle: findings %q, want %q", got, want)
	}
}

func TestRunChecksTheDeclaredVersion(t *testing.T) {
	for _, tc := range []struct {
		files map[string]string
		want  string
	}{
		{map[string]string{"a.md": "---\ntype: T\n---\n"}, "index.md: warning: the bundle has no root index.md to declare okf_version"},
		{map[string]string{"index.md": "# Root\n"}, "index.md: warning: the root index.md declares no okf_version"},
		{map[string]string{"index.md": "---\nokf_version: 0.3\n---\n"}, `index.md: warning: okf_version 0.3 is unquoted; quote it, as in okf_version: "0.3"`},
	} {
		if got := findings(writeBundle(t, tc.files)); !slices.Equal(got, []string{tc.want}) {
			t.Errorf("findings %q, want [%q]", got, tc.want)
		}
	}
}

func TestRunTreatsBlankValuesAsAbsent(t *testing.T) {
	b := writeBundle(t, map[string]string{
		"index.md": "---\nokf_version: \"0.3\"\n---\n\n* [A](a.md) - A.\n",
		"a.md":     "---\ntype: T\ndescription: A.\ngenerated: null\nverified: []\nstale_after: \"\"\nsources: []\n---\n",
	})
	if got := findings(b); len(got) != 0 {
		t.Errorf("findings %q, want none", got)
	}
}

func TestRunChecksOwnDocs(t *testing.T) {
	b, err := bundle.Load("../docs")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Run(b) {
		t.Error(f)
	}
}

func TestRunSkipsLinksOfVerbatimRecords(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.md", "---\nokf_version: \"0.3\"\n---\n\n# root\n\n* [External](external/index.md) - Records.\n")
	write("external/index.md", "# External\n\n* [Page](page.md) - A vendor page.\n")
	write("external/page.md", "---\ntype: External record\nstatus: stable\ndescription: \"A vendor page.\"\n"+
		"attribution:\n  derivation: quoted\n  authors:\n    - \"vendor:Example\"\n---\n\nSee [the guide](../guide/start.html).\n")
	b, err := bundle.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if fs := Run(b); len(fs) != 0 {
		t.Errorf("default options: findings %q, want none", fs)
	}
	fs := RunWith(b, Options{})
	want := "external/page.md:11: warning: the link to ../guide/start.html resolves to no file"
	if len(fs) != 1 || fs[0].String() != want {
		t.Errorf("no skipped types: findings %q, want [%q]", fs, want)
	}
}
