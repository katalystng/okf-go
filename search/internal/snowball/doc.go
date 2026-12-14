// Package snowball is the Go runtime of the Snowball stemming project (https://snowballstem.org/),
// copied unchanged from the go/ directory of Snowball 3.2.1 under the 3-clause BSD License in
// LICENSE. The english package is generated from algorithms/english.sbl by the same release:
//
//	snowball algorithms/english.sbl -go -o english/english_stemmer -P english \
//		-gor github.com/katalystng/okf-go/search/internal/snowball
//
// To update, build the compiler of a newer release, run that command, copy among.go, env.go, and
// util.go from its go/ directory, and refresh english/testdata/vocabulary.txt.gz from snowball-data.
package snowball
