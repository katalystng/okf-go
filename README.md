# okf-go

Tools for [Open Knowledge Format](https://github.com/open-knowledge-format/open-knowledge-format) (OKF) v0.3 bundles: markdown docs with YAML frontmatter, kept in a repository. A bundle that declares v0.2 or no version is read with the fallbacks v0.3 gives for it.

- `okf-go check` checks a bundle for conformance and for the specification's guidance: frontmatter, links, index files, and the trust and lifecycle fields.
- `okf-go viz` renders a bundle as one HTML page with a graph of its concepts and a detail pane, colored by top-level folder.

![okf-go viz rendering this repository's own docs bundle: five concepts colored by layer, with the intent selected in the detail pane](assets/viz.png)

## Install

Pin it as a Go tool in the module that holds the bundle:

```sh
go get -tool github.com/katalystng/okf-go/cmd/okf-go@latest
go tool okf-go check docs
go tool okf-go viz docs
```

Or install the binary with Homebrew, from Katalyst's public tap:

```sh
brew tap katalystng/public
brew trust katalystng/public
brew install okf-go
```

`brew trust` is a one-time step: Homebrew loads packages from a tap outside its own only after the tap is trusted.

On Linux, each [release](https://github.com/katalystng/okf-go/releases) carries an RPM and a DEB package for amd64 and arm64. Download the one for your system and install the file.

On RHEL, Fedora, and other RPM-based systems:

```sh
sudo dnf install ./okf-go_*_linux_amd64.rpm
```

On Debian, Ubuntu, and other DEB-based systems:

```sh
sudo apt install ./okf-go_*_linux_amd64.deb
```

A package installs `/usr/bin/okf-go`. A new release is a new download, since the packages come from the release page and no package repository serves them.

Each release also carries tar.gz archives for macOS and Linux on amd64 and arm64, with a checksums file that covers every download. With a Go toolchain, `go install` builds it:

```sh
go install github.com/katalystng/okf-go/cmd/okf-go@latest
```

## Usage

```sh
okf-go check [-strict] [-skip-links types] <bundle>
okf-go scan [-type t] [-tag t] [-grep text] [-current] [-stale] [-deprecated] [-unverified] [-now time] [-json] <bundle>
okf-go search [-limit n] [-type t] [-tag t] [-current] [-stale] [-deprecated] [-unverified] [-json] <bundle> <query>
okf-go mcp <bundle>
okf-go viz [-o file] [-name name] [-layers a,b,c] [-check] <bundle>
```

`okf-go scan` lists the concepts with their trust tier, status, and freshness, so a person or an agent can find what to open; its flags narrow the list. `okf-go search` ranks the concepts for a query, and `okf-go mcp` gives an agent that search and the concepts themselves as MCP tools. `okf-go viz -check` writes nothing and fails when the committed page differs from a fresh render, so CI can keep the page current. See [docs/product/usage.md](docs/product/usage.md) for wiring both into a Makefile.

## Docs

`docs/` is this project's own OKF bundle, and CI checks it with `okf-go check -strict`. [docs/viz.html](docs/viz.html) is its graph.

## License

Apache License 2.0. The viewer is adapted from the bundle viewer in [open-knowledge-format](https://github.com/GoogleCloudPlatform/open-knowledge-format); see [NOTICE](NOTICE).
