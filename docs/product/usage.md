---
type: Product Documentation
title: "Usage"
description: "How to install okf-go, run its commands, and wire them into a repository."
tags:
  - usage
sources:
  - resource: /spec/check.md
  - resource: /spec/viz.md
  - resource: /spec/scan.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# Usage

The commands implement [check](../spec/check.md), [scan](../spec/scan.md), and [viz](../spec/viz.md).

## Install as a Go tool

A Go module pins okf-go with the `tool` directive, so the version sits in `go.mod` and Dependabot proposes bumps:

```sh
go get -tool github.com/katalystng/okf-go/cmd/okf-go@latest
go tool okf-go check docs
```

## Install the binary

Homebrew installs the latest release from Katalyst's public tap, and `brew upgrade` follows new releases:

```sh
brew tap katalystng/public
brew trust katalystng/public
brew install okf-go
```

`brew trust` is a one-time step: Homebrew loads packages from a tap outside its own only after the tap is trusted.

On Linux, each GitHub release carries an RPM and a DEB package for amd64 and arm64, which install from the downloaded file.

On RHEL, Fedora, and other RPM-based systems:

```sh
sudo dnf install ./okf-go_*_linux_amd64.rpm
```

On Debian, Ubuntu, and other DEB-based systems:

```sh
sudo apt install ./okf-go_*_linux_amd64.deb
```

A package installs `/usr/bin/okf-go`. A new release is a new download.

Each release also carries tar.gz archives for macOS and Linux on amd64 and arm64, with a checksums file that covers every download.

## check

```sh
okf-go check [-strict] [-skip-links types] <bundle>
```

`-strict` fails on a warning as well as an error. `-skip-links` names the concept types whose links are
not checked, comma-separated, and defaults to `External record`. A verbatim copy of a third-party page
keeps that page's links, which point into the source site, so the check leaves them alone. An empty
value, `-skip-links ""`, checks every link.

An error means the bundle fails OKF v0.3 conformance: frontmatter that does not parse, or a reserved
`index.md` or `log.md` that breaks its rules. Everything else is a warning, such as a broken link, a
`README.md` without frontmatter, which is no concept, or a timestamp in neither RFC 3339 form. A bundle that declares `okf_version: "0.2"`, or no version, still resolves a bare path
field such as `resource: intent/okf-go.md` from the bundle root; under `"0.3"` it resolves from the
file's folder, so write it with a leading `/`.

## scan

```sh
okf-go scan [-type t] [-tag t] [-grep text] [-current] [-stale] [-deprecated] [-unverified] [-now time] [-json] <bundle>
```

scan lists a bundle's concepts before you open any of them. Each concept prints its ID, type, trust
tier, status, and freshness, then its title and description:

```text
spec/sessions  [Specification]  unverified, draft, stale since 2026-01-01
    Sessions: The session.
product/orphan  [Note]  unverified, deprecated, superseded by product/engine
    Orphan
```

The filters narrow the list and combine with AND. `-type` and `-tag` match case-insensitively,
`-grep` finds text in the ID, title, description, and tags, and `-current`, `-stale`, `-deprecated`,
and `-unverified` keep concepts in that state. `-now` measures staleness at another time, such as
`-now 2027-01-01`, and `-json` writes a JSON array for a script or an agent. For example, to find
the specs that need review:

```sh
okf-go scan -type Specification -stale docs
```

## viz

```sh
okf-go viz [-o file] [-name name] [-layers a,b,c] [-check] <bundle>
```

The page defaults to `<bundle>/viz.html`. The name defaults to the bundle folder's name, or to its parent's name when the folder is `docs`.

On the page, the search box finds text in a concept's title, ID, tags, and body. A strong amber halo marks a hit in the title, ID, or tags, and a faint one marks a hit in the body alone; the count beside the box gives both. Opening a concept while a search is active highlights the match in its text. The status, trust tier, and "Stale only" filters narrow the graph to drafts, unverified concepts, or concepts due for review, and they combine with the search, the type filter, and the legend.

## Wire into a repository

A Makefile target regenerates the page, and the verify target checks both the bundle and the page:

```make
docs-viz:
	go tool okf-go viz -layers intent,spec,decisions,product docs

verify-docs:
	go tool okf-go check docs
	go tool okf-go viz -check -layers intent,spec,decisions,product docs
```

## The viewer

The page is a port of the bundle viewer in GoogleCloudPlatform/open-knowledge-format. It loads Cytoscape 3.28.1 and marked 12.0.0 from jsdelivr, so a reader needs network access to view it.
