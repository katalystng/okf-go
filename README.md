# okf-go

Tools for [Open Knowledge Format](https://github.com/open-knowledge-format/open-knowledge-format) (OKF) v0.3 bundles: Markdown docs with YAML frontmatter, kept in a repository. A bundle that declares v0.2 or no version is read with the fallbacks v0.3 gives for it.

- `okf-go check` checks a bundle for conformance and for the specification's guidance: frontmatter, links, index files, and the trust and lifecycle fields.
- `okf-go scan` lists the concepts with their trust tier, status, and freshness, so a person or an agent finds what to open.
- `okf-go search` ranks the concepts for a query, best first, with the text around each match.
- `okf-go mcp` serves a bundle to an agent over the Model Context Protocol, with search, get, and scan tools.
- `okf-go viz` renders a bundle as one HTML page with a graph of its concepts and a detail pane, colored by top-level folder.

![okf-go viz rendering this repository's own docs bundle: five concepts colored by layer, with the intent selected in the detail pane](assets/viz.png)

## Install

Pin it as a Go tool in the module that holds the bundle:

```sh
go get -tool github.com/katalystng/okf-go/cmd/okf-go@latest
go tool okf-go check docs
```

Or install the binary with Homebrew, from Katalyst's public tap:

```sh
brew tap katalystng/public
brew trust katalystng/public
brew install okf-go
```

Each [release](https://github.com/katalystng/okf-go/releases) also carries RPM and DEB packages and tar.gz archives for macOS and Linux. [Install okf-go](docs/product/install.md) covers every route.

## Usage

```text
okf-go check [-strict] [-skip-links types] <bundle>
okf-go scan [-type t] [-tag t] [-grep text] [-current] [-stale] [-deprecated] [-unverified] [-now time] [-json] <bundle>
okf-go search [-limit n] [-type t] [-tag t] [-current] [-stale] [-deprecated] [-unverified] [-json] <bundle> <query>
okf-go mcp <bundle>
okf-go viz [-o file] [-name name] [-layers a,b,c] [-check] <bundle>
```

Flags can stand before or after the bundle. [Get started](docs/product/tutorial.md) walks through each command on a small bundle. [Check a bundle in CI](docs/product/ci.md) keeps a repository's bundle clean and its graph page current, and [Serve a bundle to an agent](docs/product/serve-mcp.md) adds the MCP server to Claude Code or Codex. The [product docs](docs/product/index.md) hold the reference for every command.

## Docs

`docs/` is this project's own OKF bundle, with its intent, specifications, and product docs. CI checks it with `okf-go check -strict`, and [docs/viz.html](docs/viz.html) is its graph.

## License

Apache License 2.0. The viewer is adapted from the bundle viewer in [open-knowledge-format](https://github.com/GoogleCloudPlatform/open-knowledge-format); see [NOTICE](NOTICE).
