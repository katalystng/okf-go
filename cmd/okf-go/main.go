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
	var err error
	switch args[0] {
	case "check":
		err = runCheck(args[1:], stdout, stderr)
	case "scan":
		err = runScan(args[1:], stdout, stderr, time.Now())
	case "search":
		err = runSearch(args[1:], stdout, stderr, time.Now())
	case "mcp":
		err = runMCP(args[1:], stdout, stderr)
	case "viz":
		err = runViz(args[1:], stdout, stderr)
	case "-h", "-help", "--help", "help":
		fmt.Fprint(stdout, usage)
		return nil
	default:
		fmt.Fprint(stderr, usage)
		return fmt.Errorf("unknown command %q", args[0])
	}
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	return err
}

func runCheck(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("check")
	strict := fs.Bool("strict", false, "fail on a warning too")
	skipLinks := fs.String("skip-links", strings.Join(check.DefaultSkipLinkTypes, ","),
		"the concept types whose links are not checked, comma-separated; empty checks every link")
	root, err := parse(fs, args, stdout, stderr)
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

func runScan(args []string, stdout, stderr io.Writer, now time.Time) error {
	fs := newFlagSet("scan")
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
	root, err := parse(fs, args, stdout, stderr)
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

func runSearch(args []string, stdout, stderr io.Writer, now time.Time) error {
	fs := newFlagSet("search")
	var opts search.Options
	fs.IntVar(&opts.Limit, "limit", search.DefaultLimit, "the most hits to show")
	fs.StringVar(&opts.Filter.Type, "type", "", "only concepts of this type, case-insensitive")
	fs.StringVar(&opts.Filter.Tag, "tag", "", "only concepts with this tag, case-insensitive")
	fs.BoolVar(&opts.Filter.Current, "current", false, "only stable and draft concepts")
	fs.BoolVar(&opts.Filter.Stale, "stale", false, "only stale concepts")
	fs.BoolVar(&opts.Filter.Deprecated, "deprecated", false, "only deprecated concepts")
	fs.BoolVar(&opts.Filter.Unverified, "unverified", false, "only unverified concepts")
	asJSON := fs.Bool("json", false, "write a JSON array of the hits")
	pos, err := parseArgs(fs, args, stdout, stderr)
	if err != nil {
		return err
	}
	if len(pos) < 2 {
		return errors.New("name a bundle directory and a query")
	}
	b, err := bundle.Load(pos[0])
	if err != nil {
		return err
	}
	opts.Now = now
	hits := search.New(b).Search(strings.Join(pos[1:], " "), opts)
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(hits)
	}
	search.Write(stdout, hits)
	fmt.Fprintf(stdout, "%d hits in %d concepts\n", len(hits), len(b.Concepts))
	return nil
}

func runMCP(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("mcp")
	root, err := parse(fs, args, stdout, stderr)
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

func runViz(args []string, stdout, stderr io.Writer) error {
	fs := newFlagSet("viz")
	out := fs.String("o", "", "the page to write (default <bundle>/viz.html)")
	name := fs.String("name", "", "the bundle's display name (default the folder's name, or its parent's name when the folder is docs)")
	layers := fs.String("layers", "", "the top-level folders in color order, comma-separated")
	verify := fs.Bool("check", false, "write nothing, and fail when the page is out of date")
	root, err := parse(fs, args, stdout, stderr)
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

// newFlagSet returns a command's flag set. Its usage opens with the command's line from usage, then
// lists the flags with their defaults.
func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage:")
		for _, line := range strings.Split(usage, "\n") {
			if strings.HasPrefix(line, "  okf-go "+name+" ") {
				fmt.Fprintln(fs.Output(), line)
			}
		}
		fs.PrintDefaults()
	}
	return fs
}

// parse parses the flags and returns the one bundle argument.
func parse(fs *flag.FlagSet, args []string, stdout, stderr io.Writer) (string, error) {
	pos, err := parseArgs(fs, args, stdout, stderr)
	if err != nil {
		return "", err
	}
	if len(pos) != 1 {
		return "", errors.New("name one bundle directory")
	}
	return pos[0], nil
}

// parseArgs parses the flags wherever they stand among args and returns the positional arguments in
// their order. The flag package stops at the first argument that is no flag, so each stop takes that
// argument and parses the rest again. "--" ends the flags, and every argument after it is
// positional; a flag whose value is "--" takes it after "=", as -grep=--.
//
// -h prints the command's usage to stdout and returns flag.ErrHelp, which run turns into exit 0. Any
// other flag error prints the usage to stderr and returns the error.
func parseArgs(fs *flag.FlagSet, args []string, stdout, stderr io.Writer) ([]string, error) {
	fs.SetOutput(io.Discard)
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fs.SetOutput(stdout)
			} else {
				fs.SetOutput(stderr)
			}
			fs.Usage()
			return nil, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			return pos, nil
		}
		if n := len(args) - len(rest); n > 0 && args[n-1] == "--" {
			return append(pos, rest...), nil
		}
		pos = append(pos, rest[0])
		args = rest[1:]
	}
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
