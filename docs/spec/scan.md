---
type: Specification
title: "scan"
description: "The requirements for okf-go scan: the concepts a bundle lists, the signals each shows, and how filters narrow the list."
tags:
  - scan
sources:
  - resource: /intent/okf-go.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# scan

Rests on [the intent](../intent/okf-go.md). It is the listing a person or an agent reads before opening any concept, and the Go counterpart of the `scan.py` script in the upstream okf-consume skill.

## Governed paths

```yaml
paths:
  - scan/**
  - cmd/okf-go/**
```

## Requirements

- Listing: a run lists each concept of the bundle, sorted by ID, with its type, trust tier, status, freshness, title, and description. A Markdown file that is no concept is left out (OKF v0.3 section 3.2).
- Signals: the trust tier, status, and staleness come from the same rules as check and viz, so the three commands agree (sections 5.3 to 5.5). A `stale_after` that fails to parse lists as stale.
- Replacement: a deprecated concept whose `superseded_by` resolves to a concept shows that concept's ID.
- Filters: `-type` and `-tag` match case-insensitively, and `-grep` matches text case-insensitively in the ID, title, description, and tags. `-current` keeps stable and draft concepts, `-stale` keeps stale ones, `-deprecated` keeps deprecated ones, and `-unverified` keeps unverified ones. Filters combine with AND.
- Clock: `-now` sets the instant staleness is measured at, in either timestamp form of section 5.
- Output: text by default, one entry per concept and a count of the listed concepts. `-json` writes a JSON array of the listed concepts instead.
- Reading only: a run writes nothing and exits 0 whatever it lists. A flag or bundle it cannot use exits 2.
