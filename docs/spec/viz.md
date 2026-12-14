---
type: Specification
title: "viz"
description: "The requirements for okf-go viz: the page a bundle renders as, and how a committed page stays current."
tags:
  - viz
sources:
  - resource: /intent/okf-go.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# viz

Rests on [the intent](../intent/okf-go.md).

## Governed paths

```yaml
paths:
  - viz/**
  - cmd/okf-go/**
```

## Requirements

- Page: a bundle renders as one HTML file that holds its data and its code, with each concept a node and a detail pane for the selected one.
- Concepts: only concepts are nodes. A Markdown file without frontmatter or `type` is left out (OKF v0.3 section 3.2).
- Edges: a relative link and a bundle-relative link to a concept each draw an edge. A `sources` entry that names a concept draws a dashed edge, and any other path field that names one, such as `superseded_by`, draws a dotted edge (section 6.4).
- Signals: the trust tier counts only verification events at or after `generated.at` (section 5.3). A `stale_after` that fails to parse shows as malformed and stale, never fresh (section 5.5).
- Layers: each concept takes the color of its top-level folder. `-layers` orders the folders, and the legend dims every other layer on a click.
- Search: the search box matches a concept's title, ID, tags, and body text, case-insensitively, and dims every other concept. A hit in the title, ID, or tags marks the node apart from a hit in the body alone, and the page counts both. The detail pane highlights the match in the body.
- Filters: type, status (stable, draft, deprecated, or any other value), trust tier, and stale-only filters dim the concepts that fail them. The filters, the search, and the legend combine with AND.
- Fields beyond OKF: a concept whose frontmatter holds `summary` or `attribution` shows it in the detail pane.
- Sources: a `sources` entry whose resource names a concept opens that concept from the detail pane.
- Stability: the page depends on the bundle alone. Staleness, which depends on the time of viewing, is computed in the page.
- Currency: `okf-go viz -check` writes nothing and exits 1 when the page on disk differs from a fresh render, so a repository can commit its page and check it.
