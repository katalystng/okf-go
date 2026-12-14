// Command okf-go works with Open Knowledge Format (OKF) v0.3 bundles.
//
//	okf-go check [-strict] [-skip-links types] <bundle>
//	okf-go scan [-type t] [-tag t] [-grep text] [-current] [-stale] [-deprecated] [-unverified] [-now time] [-json] <bundle>
//	okf-go search [-limit n] [-type t] [-tag t] [-current] [-stale] [-deprecated] [-unverified] [-json] <bundle> <query>
//	okf-go mcp <bundle>
//	okf-go viz [-o file] [-name name] [-layers a,b,c] [-check] <bundle>
//
// check reports conformance errors and guidance warnings, and exits 1 on an error, or on a warning
// with -strict. scan lists the bundle's concepts with their trust tier, status, and freshness,
// narrowed by its filters. search ranks the concepts for a query. mcp serves scan, search, and get
// to an MCP client over stdin and stdout. viz writes the bundle's graph page, by default to viz.html
// in the bundle; with -check it writes nothing and exits 1 when the file differs from a fresh render.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/katalystng/okf-go/bundle"
	"github.com/katalystng/okf-go/check"
	"github.com/katalystng/okf-go/mcpserver"
	"github.com/katalystng/okf-go/scan"
	"github.com/katalystng/okf-go/search"
	"github.com/katalystng/okf-go/viz"
)

const usage = `usage:
  okf-go check [-strict] [-skip-links types] <bundle>
  okf-go scan [-type t] [-tag t] [-grep text] [-current] [-stale] [-deprecated] [-unverified] [-now time] [-json] <bundle>
  okf-go search [-limit n] [-type t] [-tag t] [-current] [-stale] [-deprecated] [-unverified] [-json] <bundle> <query>
  okf-go mcp <bundle>
  okf-go viz [-o file] [-name name] [-layers a,b,c] [-check] <bundle>
`

// errFailed marks a run that reported its own failure and needs no further message.
var errFailed = errors.New("failed")

func main() {
	err := run(os.Args[1:], os.Stdout, os.Stderr)
	switch {
	case err == nil:
	case errors.Is(err, errFailed):
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, "okf-go:", err)
		os.Exit(2)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return errors.New("name a command")
	}
	switch args[0] {
	case "check":
		return runCheck(args[1:], stdout)
	case "scan":
		return runScan(args[1:], stdout, time.Now())
	case "search":
		return runSearch(args[1:], stdout, time.Now())
	case "mcp":
		return runMCP(args[1:])
	case "viz":
		return runViz(args[1:], stdout)
	case "-h", "-help", "--help", "help":
		fmt.Fprint(stdout, usage)
		return nil
	}
	fmt.Fprint(stderr, usage)
	return fmt.Errorf("unknown command %q", args[0])
}

func runCheck(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	strict := fs.Bool("strict", false, "fail on a warning too")
	skipLinks := fs.String("skip-links", strings.Join(check.DefaultSkipLinkTypes, ","),
		"the concept types whose links are not checked, comma-separated; empty checks every link")
	root, err := parse(fs, args)
	if err != nil {
		return err
	}
	b, err := bundle.Load(root)
	if err != nil {
		return err
	}
	findings := check.RunWith(b, check.Options{SkipLinkTypes: splitList(*skipLinks)})
	errs, warns := 0, 0
	for _, f := range findings {
		fmt.Fprintln(stdout, f)
		if f.Severity == check.Error {
			errs++
		} else {
			warns++
		}
	}
	fmt.Fprintf(stdout, "%d concepts, %d errors, %d warnings\n", len(b.Concepts), errs, warns)
	if errs > 0 || (*strict && warns > 0) {
		return errFailed
	}
	return nil
}

func runScan(args []string, stdout io.Writer, now time.Time) error {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	var f scan.Filter
	fs.StringVar(&f.Type, "type", "", "only concepts of this type, case-insensitive")
	fs.StringVar(&f.Tag, "tag", "", "only concepts with this tag, case-insensitive")
	fs.StringVar(&f.Grep, "grep", "", "only concepts whose ID, title, description, or tags hold this text")
	fs.BoolVar(&f.Current, "current", false, "only stable and draft concepts")
	fs.BoolVar(&f.Stale, "stale", false, "only stale concepts")
	fs.BoolVar(&f.Deprecated, "deprecated", false, "only deprecated concepts")
	fs.BoolVar(&f.Unverified, "unverified", false, "only unverified concepts")
	at := fs.String("now", "", "measure staleness at this RFC 3339 date-time or date (default the current time)")
	asJSON := fs.Bool("json", false, "write a JSON array of the listed concepts")
	root, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *at != "" {
		t, ok := bundle.ParseTime(*at)
		if !ok {
			return fmt.Errorf("-now %q is neither an RFC 3339 date-time with an offset nor a date", *at)
		}
		now = t
	}
	b, err := bundle.Load(root)
	if err != nil {
		return err
	}
	entries := scan.Run(b, f, now)
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(entries)
	}
	scan.Write(stdout, entries)
	fmt.Fprintf(stdout, "%d of %d concepts\n", len(entries), len(b.Concepts))
	return nil
}

func runSearch(args []string, stdout io.Writer, now time.Time) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	var opts search.Options
	fs.IntVar(&opts.Limit, "limit", search.DefaultLimit, "the most hits to show")
	fs.StringVar(&opts.Filter.Type, "type", "", "only concepts of this type, case-insensitive")
	fs.StringVar(&opts.Filter.Tag, "tag", "", "only concepts with this tag, case-insensitive")
	fs.BoolVar(&opts.Filter.Current, "current", false, "only stable and draft concepts")
	fs.BoolVar(&opts.Filter.Stale, "stale", false, "only stale concepts")
	fs.BoolVar(&opts.Filter.Deprecated, "deprecated", false, "only deprecated concepts")
	fs.BoolVar(&opts.Filter.Unverified, "unverified", false, "only unverified concepts")
	asJSON := fs.Bool("json", false, "write a JSON array of the hits")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 2 {
		return errors.New("name a bundle directory and a query")
	}
	b, err := bundle.Load(fs.Arg(0))
	if err != nil {
		return err
	}
	opts.Now = now
	hits := search.New(b).Search(strings.Join(fs.Args()[1:], " "), opts)
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(hits)
	}
	search.Write(stdout, hits)
	fmt.Fprintf(stdout, "%d hits in %d concepts\n", len(hits), len(b.Concepts))
	return nil
}

func runMCP(args []string) error {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	root, err := parse(fs, args)
	if err != nil {
		return err
	}
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	found, ok := findBundle(wd, root)
	if !ok {
		return fmt.Errorf("no bundle directory at %s, from the working directory %s or a parent up to its repository root", root, wd)
	}
	return mcpserver.Run(context.Background(), found, version())
}

// findBundle resolves a bundle path for mcp. A client starts the server in a directory of its
// choosing, such as a subdirectory of the repository, so a relative path that names no directory
// there is tried in each parent in turn, up to the first that holds .git, as git finds its own
// directory.
func findBundle(wd, root string) (string, bool) {
	isDir := func(p string) bool {
		info, err := os.Stat(p)
		return err == nil && info.IsDir()
	}
	if filepath.IsAbs(root) {
		return root, isDir(root)
	}
	for dir := wd; ; dir = filepath.Dir(dir) {
		if p := filepath.Join(dir, root); isDir(p) {
			return p, true
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil || filepath.Dir(dir) == dir {
			return "", false
		}
	}
}

// version returns the module version the build recorded, or "(devel)".
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

func runViz(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("viz", flag.ContinueOnError)
	out := fs.String("o", "", "the page to write (default <bundle>/viz.html)")
	name := fs.String("name", "", "the bundle's display name (default the folder's name)")
	layers := fs.String("layers", "", "the top-level folders in color order, comma-separated")
	verify := fs.Bool("check", false, "write nothing, and fail when the page is out of date")
	root, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *out == "" {
		*out = filepath.Join(root, "viz.html")
	}
	if *name == "" {
		abs, err := filepath.Abs(root)
		if err != nil {
			return err
		}
		*name = viz.DefaultName(filepath.ToSlash(abs))
	}
	b, err := bundle.Load(root)
	if err != nil {
		return err
	}
	opts := viz.Options{Name: *name}
	if *layers != "" {
		opts.Layers = strings.Split(*layers, ",")
	}
	page, stats, err := viz.Render(b, opts)
	if err != nil {
		return err
	}
	if *verify {
		current, err := os.ReadFile(*out)
		if err != nil || !bytes.Equal(current, page) {
			fmt.Fprintf(stdout, "%s is out of date; run okf-go viz to regenerate it\n", *out)
			return errFailed
		}
		return nil
	}
	if err := os.WriteFile(*out, page, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "wrote %s: %d concepts, %d edges, %d bytes\n", *out, stats.Concepts, stats.Edges, stats.Bytes)
	return nil
}

// parse parses the flags and returns the one bundle argument.
func parse(fs *flag.FlagSet, args []string) (string, error) {
	if err := fs.Parse(args); err != nil {
		return "", err
	}
	if fs.NArg() != 1 {
		return "", errors.New("name one bundle directory")
	}
	return fs.Arg(0), nil
}

// splitList splits a comma-separated flag value into its trimmed, non-empty items.
func splitList(v string) []string {
	var items []string
	for _, item := range strings.Split(v, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}
