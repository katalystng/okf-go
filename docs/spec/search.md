---
type: Specification
title: "search"
description: "The requirements for okf-go search: how a query ranks a bundle's concepts and what each hit shows."
tags:
  - search
sources:
  - resource: /intent/okf-go.md
  - resource: /spec/scan.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# search

Rests on [the intent](../intent/okf-go.md). Where [scan](scan.md) filters a listing, search ranks the concepts that answer a question. The `okf-go search` command and the search tool of [mcp](mcp.md) run the same engine.

## Governed paths

```yaml
paths:
  - search/**
  - cmd/okf-go/**
```

## Requirements

- Corpus: each concept of the bundle is indexed by its title, ID, description, tags, and body text. A Markdown file that is no concept is left out (OKF v0.3 section 3.2).
- Ranking: hits rank by BM25F, the field-weighted form of BM25. A term in the title weighs most, then the ID, description, and tags, then the body.
- Terms: matching is case-insensitive, and a plural matches its singular, as `specs` matches `spec`. A link's destination is no body text, so a word found only in a URL is no hit.
- Phrases: a quoted phrase in the query, such as `"stale after"`, matches only concepts that hold the phrase exactly.
- Hits: each hit shows the concept's ID, title, type, trust tier, status, freshness, score, and a snippet of the text around the query terms.
- Filters: the [scan](scan.md) filters (type, tag, current, stale, deprecated, unverified) narrow the hits.
- Limit: a search returns the 10 best hits unless it asks for another count.
- Reading only: search writes nothing. A query that matches nothing returns no hits and exits 0.
