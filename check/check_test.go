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
		"product/index.md: warning: the index leaves out orphan.md",
		"product/index.md:3: warning: the entry for product/engine.md differs from its description",
		"product/orphan.md: error: the frontmatter has no type",
		"spec/sessions.md:16: warning: the link to missing.md resolves to no file",
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings:\n%q\nwant:\n%q", got, want)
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
	write("index.md", "---\nokf_version: \"0.2\"\n---\n\n# root\n\n* [External](external/index.md) - Records.\n")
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
