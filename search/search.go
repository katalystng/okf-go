// Package search ranks the concepts of an OKF v0.3 bundle for a query. It scores with BM25F, the
// field-weighted form of BM25: a term in a concept's title weighs most, then its ID, description,
// and tags, then its body. Terms match case-insensitively, a plural matches its singular through the
// S-stemmer, and a quoted phrase must appear as written. The index lives in memory and is built from
// a loaded bundle; the okf-go search command and the mcp server share it.
package search

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/katalystng/okf-go/bundle"
	"github.com/katalystng/okf-go/scan"
)

// DefaultLimit is the number of hits a search returns when it asks for no other count.
const DefaultLimit = 10

// BM25 parameters: k1 saturates term frequency, and b scales the length normalization. These are
// the values the literature settles on for general text.
const (
	k1 = 1.2
	b  = 0.75
)

// The weight of a term found in each field.
var weights = struct{ title, id, description, tags, body float64 }{3, 2, 2, 2, 1}

// Hit is one ranked concept.
type Hit struct {
	scan.Entry
	Score float64 `json:"score"`
	// Matched names the fields that hold a query term: title, id, description, tags, or body.
	Matched []string `json:"matched"`
	// Snippet is the text around the query terms, from the body or else the description.
	Snippet string `json:"snippet"`
}

// Options adjusts a search.
type Options struct {
	// Filter narrows the hits, as it narrows a scan.
	Filter scan.Filter
	// Limit caps the hits; zero means DefaultLimit.
	Limit int
	// Now is the instant staleness is measured at.
	Now time.Time
}

// Index is a bundle prepared for search.
type Index struct {
	bundle *bundle.Bundle
	docs   []doc
	df     map[string]int
	avgLen float64
}

type doc struct {
	concept *bundle.Concept
	// tf holds each term's frequency, weighted by the field it appears in.
	tf map[string]float64
	// fields holds the terms of each field, for Matched.
	fields map[string]map[string]bool
	length float64
	// flat is every field's text, lowercased with punctuation turned to spaces, for phrases.
	flat string
	// body is the body as plain text, for snippets.
	body string
}

// New indexes the bundle's concepts.
func New(bd *bundle.Bundle) *Index {
	idx := &Index{bundle: bd, df: map[string]int{}}
	total := 0.0
	for _, c := range bd.Concepts {
		d := doc{concept: c, tf: map[string]float64{}, fields: map[string]map[string]bool{}, body: plainText(c.Body)}
		parts := []struct {
			name   string
			text   string
			weight float64
		}{
			{"title", c.String("title"), weights.title},
			{"id", c.ID, weights.id},
			{"description", c.String("description"), weights.description},
			{"tags", strings.Join(c.Strings("tags"), " "), weights.tags},
			{"body", d.body, weights.body},
		}
		var flat []string
		for _, p := range parts {
			terms := tokens(p.text)
			d.fields[p.name] = map[string]bool{}
			for _, t := range terms {
				d.tf[t] += p.weight
				d.fields[p.name][t] = true
			}
			d.length += p.weight * float64(len(terms))
			flat = append(flat, normalize(p.text))
		}
		d.flat = " " + strings.Join(flat, " ") + " "
		for t := range d.tf {
			idx.df[t]++
		}
		total += d.length
		idx.docs = append(idx.docs, d)
	}
	if len(idx.docs) > 0 {
		idx.avgLen = total / float64(len(idx.docs))
	}
	return idx
}

// Search ranks the concepts for the query, best first. A concept needs at least one query term to
// rank, and every quoted phrase. Ties rank by ID.
func (idx *Index) Search(query string, opts Options) []Hit {
	terms, phrases := parseQuery(query)
	if len(terms) == 0 {
		return []Hit{}
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}
	n := float64(len(idx.docs))
	hits := []Hit{}
	for _, d := range idx.docs {
		if !hasPhrases(d.flat, phrases) {
			continue
		}
		score := 0.0
		for _, t := range terms {
			tf := d.tf[t]
			if tf == 0 {
				continue
			}
			df := float64(idx.df[t])
			idf := math.Log(1 + (n-df+0.5)/(df+0.5))
			norm := k1 * (1 - b + b*d.length/idx.avgLen)
			score += idf * tf * (k1 + 1) / (tf + norm)
		}
		if score == 0 {
			continue
		}
		e := scan.Describe(idx.bundle, d.concept, opts.Now)
		if !opts.Filter.Match(e) {
			continue
		}
		hits = append(hits, Hit{
			Entry:   e,
			Score:   math.Round(score*1000) / 1000,
			Matched: d.matched(terms),
			Snippet: snippet(d, terms),
		})
	}
	slices.SortStableFunc(hits, func(a, c Hit) int {
		if a.Score != c.Score {
			if a.Score > c.Score {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ID, c.ID)
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}

func (d doc) matched(terms []string) []string {
	var out []string
	for _, f := range []string{"title", "id", "description", "tags", "body"} {
		if slices.ContainsFunc(terms, func(t string) bool { return d.fields[f][t] }) {
			out = append(out, f)
		}
	}
	return out
}

var phraseRE = regexp.MustCompile(`"([^"]*)"`)

// parseQuery splits a query into its stemmed terms, each once, and its quoted phrases, normalized.
// A phrase's words count as terms too.
func parseQuery(q string) (terms, phrases []string) {
	for _, m := range phraseRE.FindAllStringSubmatch(q, -1) {
		if p := normalize(m[1]); p != "" {
			phrases = append(phrases, p)
		}
	}
	for _, t := range tokens(strings.ReplaceAll(q, `"`, " ")) {
		if !slices.Contains(terms, t) {
			terms = append(terms, t)
		}
	}
	return terms, phrases
}

func hasPhrases(flat string, phrases []string) bool {
	for _, p := range phrases {
		if !strings.Contains(flat, " "+p+" ") {
			return false
		}
	}
	return true
}

// tokens splits text into lowercase stemmed terms of two characters or more, breaking at every rune
// that is neither a letter nor a digit.
func tokens(text string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(text), notWordRune) {
		if len(w) >= 2 {
			out = append(out, stem(w))
		}
	}
	return out
}

func notWordRune(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }

// normalize lowercases text and turns each run of runes that are neither letters nor digits into a
// single space, so a phrase matches across punctuation, as "stale after" matches stale_after.
func normalize(text string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(text), notWordRune), " ")
}

// stem removes a plural ending with the S-stemmer (Harman, 1991): -ies becomes -y, -es becomes -e,
// and -s goes, except after a, e, or o before -es and -ies, and in -us and -ss. It leaves short words
// alone, and both the index and the query pass through it, so a stem needs only to be consistent.
func stem(w string) string {
	n := len(w)
	switch {
	case n > 4 && strings.HasSuffix(w, "ies") && !strings.HasSuffix(w, "eies") && !strings.HasSuffix(w, "aies"):
		return w[:n-3] + "y"
	case n > 3 && strings.HasSuffix(w, "es") && !strings.HasSuffix(w, "aes") && !strings.HasSuffix(w, "ees") && !strings.HasSuffix(w, "oes"):
		return w[:n-1]
	case n > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "us") && !strings.HasSuffix(w, "ss"):
		return w[:n-1]
	}
	return w
}

var (
	mdLinkRE   = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	mdRefDefRE = regexp.MustCompile(`^ {0,3}\[[^\]^][^\]]*\]:`)
	mdRefUseRE = regexp.MustCompile(`\[([^\]]+)\]\[[^\]]*\]`)
	autolinkRE = regexp.MustCompile(`<[A-Za-z][A-Za-z0-9+.-]*:[^>\s]*>`)
	htmlTagRE  = regexp.MustCompile(`</?[A-Za-z][^>]*>`)
)

// plainText turns a Markdown body into its visible text on one line: a link keeps its text and
// drops its destination, a reference definition and an autolink go, and markup characters and
// HTML tags become spaces. Code keeps its backticks and underscores, so an identifier reads as
// written.
func plainText(md string) string {
	lines := strings.Split(md, "\n")
	kept := lines[:0]
	for _, l := range lines {
		if !mdRefDefRE.MatchString(l) {
			kept = append(kept, l)
		}
	}
	s := strings.Join(kept, "\n")
	if strings.Contains(s, "](") {
		s = mdLinkRE.ReplaceAllString(s, "$1")
	}
	if strings.Contains(s, "][") {
		s = mdRefUseRE.ReplaceAllString(s, "$1")
	}
	if strings.Contains(s, "<") {
		s = autolinkRE.ReplaceAllString(s, " ")
		s = htmlTagRE.ReplaceAllString(s, " ")
	}
	return flatten(s)
}

// flatten collapses whitespace to single spaces and turns markup into spaces: emphasis asterisks,
// strikethrough tildes, table pipes, and the # and > that open a heading or quote.
func flatten(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	space := true
	for i := 0; i < len(s); i++ {
		ch := s[i]
		markup := ch == '*' || ch == '|' || (ch == '~' && i+1 < len(s) && s[i+1] == '~') ||
			((ch == '#' || ch == '>') && space)
		if markup && ch == '~' {
			i++
		}
		if markup || ch == ' ' || ch == '\n' || ch == '\t' || ch == '\r' {
			if !space {
				sb.WriteByte(' ')
				space = true
			}
			continue
		}
		sb.WriteByte(ch)
		space = false
	}
	return strings.TrimSpace(sb.String())
}

// Write prints the hits as text: the scan line of each concept with its score, then its snippet.
func Write(w io.Writer, hits []Hit) {
	for _, h := range hits {
		var line bytes.Buffer
		scan.Write(&line, []scan.Entry{h.Entry})
		head, rest, _ := strings.Cut(line.String(), "\n")
		fmt.Fprintf(w, "%s  (%.2f)\n%s", head, h.Score, rest)
		if h.Snippet != "" {
			fmt.Fprintf(w, "    %s\n", h.Snippet)
		}
	}
}

// snippetWidth is the length of a snippet in bytes, before it is trimmed to whole words.
const snippetWidth = 200

// snippet returns the window of the body that holds the most distinct query terms, trimmed to whole
// words, or the description when the body holds none.
func snippet(d doc, terms []string) string {
	type pos struct {
		at   int
		term string
	}
	var found []pos
	text := d.body
	for i := 0; i < len(text); {
		start := strings.IndexFunc(text[i:], func(r rune) bool { return !notWordRune(r) })
		if start < 0 {
			break
		}
		start += i
		end := strings.IndexFunc(text[start:], notWordRune)
		if end < 0 {
			end = len(text)
		} else {
			end += start
		}
		if w := strings.ToLower(text[start:end]); len(w) >= 2 && slices.Contains(terms, stem(w)) {
			found = append(found, pos{start, stem(w)})
		}
		i = end
	}
	if len(found) == 0 {
		if desc := d.concept.String("description"); desc != "" {
			return desc
		}
		return clip(text, 0)
	}
	best, bestCount := found[0].at, 0
	for i, p := range found {
		seen := map[string]bool{}
		for _, q := range found[i:] {
			if q.at-p.at > snippetWidth*3/4 {
				break
			}
			seen[q.term] = true
		}
		if len(seen) > bestCount {
			best, bestCount = p.at, len(seen)
		}
	}
	return clip(text, best-snippetWidth/4)
}

// clip returns about snippetWidth bytes of text from start, widened to whole words, with an
// ellipsis at each cut end.
func clip(text string, start int) string {
	start = max(0, start)
	end := min(len(text), start+snippetWidth)
	for start > 0 && text[start-1] != ' ' {
		start--
	}
	for end < len(text) && text[end] != ' ' {
		end++
	}
	out := strings.TrimSpace(text[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(text) {
		out += "…"
	}
	return out
}
