---
type: Product Documentation
title: "How okf-go reads a bundle"
description: "Explanation of the model behind okf-go: what a bundle and a concept are, why check splits errors from warnings, where the signals come from, how links become a graph, and why the viz page stays stable."
summary: "okf-go reads an OKF bundle as a set of concepts with links between them, and computes each concept's trust tier, status, and freshness one way for every command. check fails on conformance and warns on guidance, and viz renders a page that changes only when the bundle does."
tags:
  - explanation
sources:
  - resource: /intent/okf-go.md
  - resource: /spec/check.md
  - resource: /spec/viz.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# How okf-go reads a bundle

okf-go works on docs kept in a repository as an [Open Knowledge Format](https://github.com/open-knowledge-format/open-knowledge-format) (OKF) bundle. The [intent](../intent/okf-go.md) gives the reason for one shared tool: each repository that pins it checks and renders its bundle the same way. This page describes the model the commands share. The [command-line reference](cli.md) states the exact rules.

## Bundles and concepts

A bundle is a folder of Markdown files. A file that opens with YAML frontmatter and names a `type` is a concept: one unit of knowledge, such as a spec, a runbook, or a decision. Its ID is its path without `.md`, so the ID and the location are one fact.

Two filenames are reserved. An `index.md` lists the concepts and folders beside it, so a reader can walk the bundle from its root. A `log.md` records changes under date headings. The root `index.md` also describes the bundle as a whole and declares the OKF version it follows.

A Markdown file without a `type` stays in the folder and is no concept. A `README.md` for GitHub readers is the usual case. okf-go leaves such a file out of every listing and graph, and `check` names it with a warning, so an author who meant a concept sees the missing field.

## Errors and warnings

OKF states some rules as MUST and others as SHOULD. `check` follows that line. A broken MUST is an error: frontmatter that fails to parse, or a reserved file that breaks its rules. A consumer cannot read such a bundle as the author meant it.

A broken SHOULD is a warning: a link to a missing file, an index that leaves a concept out, or a malformed timestamp. OKF has consumers accept these, so a bundle with warnings still reads. A repository that keeps its docs clean runs `check -strict`, which fails on a warning too.

## Signals

A reader weighs a concept before trusting it. OKF gives three signals for that, and okf-go computes each one in a single place, so `scan`, `search`, `mcp`, and `viz` agree.

- Trust tier: a concept records who generated it and who verified it. A verification counts only when it comes at or after the generation, so a regenerated concept drops back to `unverified` until someone checks the new text. A person's review outranks a machine's.
- Status: `draft`, `stable`, or `deprecated`. A deprecated concept can name its replacement with `superseded_by`, and okf-go follows that path to the replacement's ID.
- Freshness: `stale_after` sets the date a concept is due for review. A value that fails to parse reads as stale, so a typo surfaces as a concept to review.

## Links and the graph

Concepts point at each other in two ways. A Markdown link in the body is one. A path field in the frontmatter is the other, such as a `sources` entry or `superseded_by`. Together they form the bundle's graph: `viz` draws it, and the `get` tool of `mcp` returns each concept's links and backlinks.

A path that starts with `/` resolves from the bundle root, and any other path from the file's folder. A path that leaves the bundle root is external, and okf-go reads nothing outside the bundle. That boundary lets a tool serve a bundle to an agent with no reach into the rest of the file system.

OKF v0.2 resolved a bare path field from the bundle root. A bundle that declares v0.2, or no version, still reads that way, so it keeps working before its authors move it to v0.3.

## Layers

Repositories that keep their docs in this format sort concepts into top-level folders by what they hold, such as `intent`, `spec`, and `product`. okf-go treats each top-level folder as a layer and colors the graph by it. `-layers` sets the color order, so the same layer takes the same color in every repository that passes the same list.

## Finding a concept

`scan` and `search` answer different questions. `scan` lists every concept with its signals and narrows the list with exact filters, which suits a survey such as "which specs are stale". `search` ranks the concepts for a question in words and weights a title match above a body match, which suits "where is the retry policy described". `mcp` gives an agent both, plus `get` to read a concept, and it reloads the bundle when a file changes, so an agent that edits the docs reads its own edits.

## A page that stays current

`viz` writes a page that a repository commits beside its docs. The page holds the bundle's data and depends on nothing else, so a render of an unchanged bundle gives the same bytes. Staleness depends on the day the page is viewed, so the browser computes it, and the page stays the same as days pass. That makes `viz -check` a reliable test in CI: it fails only when the bundle changed and the page did not.
