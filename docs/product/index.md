# Product

What the okf-go commands do and how to use them, derived from the code. The pages follow the Diátaxis kinds: a tutorial to learn, how-to guides for tasks, reference to look up a fact, and an explanation of the model.

## Tutorial

* [Get started](tutorial.md) - A tutorial that builds a small bundle from an empty folder, checks it, fixes a finding, lists and searches its concepts, and renders its graph page.

## How-to guides

* [Install okf-go](install.md) - How to install okf-go as a Go tool pinned in a module, from the Homebrew tap, from an RPM or DEB package, from a release archive, or with go install.
* [Check a bundle in CI](ci.md) - How to check a repository's bundle and keep its committed viz page current, with Makefile targets and a GitHub Actions job.
* [Serve a bundle to an agent](serve-mcp.md) - How to give Claude Code or Codex the search, get, and scan tools over a repository's bundle with okf-go mcp.
* [Move a bundle to OKF v0.3](migrate.md) - How to move a bundle that declares OKF v0.2, or no version, to v0.3: declare the version, fix the path fields check reports, and regenerate the viz page.

## Reference

* [Command line](cli.md) - Reference for what every okf-go command shares: the invocation, flag order, help, exit statuses, the files a command reads, the signals of a concept, and what the build leaves out.
* [okf-go check](check.md) - Reference for okf-go check: its flags, its output, every finding it reports with its severity, and its exit status.
* [okf-go scan](scan.md) - Reference for okf-go scan: its filters, its text and JSON output, and the fields of a listed concept.
* [okf-go search](search.md) - Reference for okf-go search: the query syntax, how hits rank, the filters, and the text and JSON output.
* [okf-go mcp](mcp.md) - Reference for okf-go mcp: how the server finds its bundle, the instructions it gives a client, its three tools with their arguments and results, and when it reloads.
* [okf-go viz](viz.md) - Reference for okf-go viz: its flags, the page it writes, the graph's nodes, edges, and colors, the page's controls and detail pane, and the -check mode.

## Explanation

* [How okf-go reads a bundle](concepts.md) - Explanation of the model behind okf-go: what a bundle and a concept are, why check splits errors from warnings, where the signals come from, how links become a graph, and why the viz page stays stable.
