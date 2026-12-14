package english

import (
	"bufio"
	"compress/gzip"
	"os"
	"strings"
	"testing"

	"github.com/katalystng/okf-go/search/internal/snowball"
)

// TestVocabulary stems the Snowball project's English sample vocabulary and compares each stem with
// the project's expected output. testdata/vocabulary.txt.gz holds english/voc.txt and
// english/output.txt from github.com/snowballstem/snowball-data at commit ca1919d397e1, one word and
// its stem to a line.
func TestVocabulary(t *testing.T) {
	f, err := os.Open("testdata/vocabulary.txt.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	words, bad := 0, 0
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		word, want, ok := strings.Cut(sc.Text(), " ")
		if !ok {
			t.Fatalf("line %d has no stem: %q", words+1, sc.Text())
		}
		words++
		env := snowball.NewEnv(word)
		Stem(env)
		if got := env.Current(); got != want {
			if bad++; bad <= 10 {
				t.Errorf("Stem(%q) = %q, want %q", word, got, want)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if words < 40000 || bad > 0 {
		t.Errorf("%d of %d words stem wrong", bad, words)
	}
}
