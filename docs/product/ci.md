---
type: Product Documentation
title: "Check a bundle in CI"
description: "How to check a repository's bundle and keep its committed viz page current, with Makefile targets and a GitHub Actions job."
summary: "Add a docs-viz target that regenerates the page and a verify-docs target that runs check -strict and viz -check, then run verify-docs in CI. A pull request that changes the docs without regenerating the page fails."
tags:
  - how-to
  - ci
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# Check a bundle in CI

This guide wires okf-go into a repository whose docs live in `docs/`, so CI fails on a broken bundle or a stale graph page. It assumes okf-go is pinned as a Go tool, as [Install okf-go](install.md) shows. Without the pin, replace `go tool okf-go` with `okf-go`.

## Add the Makefile targets

```make
# The layers order the graph's colors.
LAYERS := intent,spec,product

.PHONY: docs-viz verify-docs

docs-viz:
	go tool okf-go viz -layers $(LAYERS) docs

verify-docs:
	go tool okf-go check -strict docs
	go tool okf-go viz -check -layers $(LAYERS) docs
```

Set `LAYERS` to the repository's top-level folders under `docs/`, in the color order you want. `viz -check` passes only with the same `-layers` and `-name` as the render that wrote the page, so both targets share the variable.

## Commit the page

```sh
make docs-viz
git add docs/viz.html
```

Run `make docs-viz` after each change to the docs, and commit the page with the change.

## Run the check in CI

A GitHub Actions job that runs on each pull request:

```yaml
name: Docs

on:
  pull_request:
  push:
    branches: [main]

permissions:
  contents: read

jobs:
  docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with:
          go-version-file: go.mod
      - run: make verify-docs
```

## Read a failure

`check -strict` prints each finding and exits 1:

```text
index.md: warning: the index leaves out the folder runbooks/
2 concepts, 0 errors, 1 warnings
```

Fix the file the finding names. [okf-go check](check.md) lists every finding and what it means.

`viz -check` prints one line and exits 1 when the page differs from a fresh render:

```text
docs/viz.html is out of date; run okf-go viz to regenerate it
```

Run `make docs-viz` and commit the page.

## Drop -strict

Without `-strict`, `check` fails on errors alone, and a broken link or an index gap passes. Use it for a bundle that carries known warnings, such as a migration in progress, and return to `-strict` once the warnings are fixed.
