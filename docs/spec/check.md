---
type: Specification
title: "check"
description: "The requirements for okf-go check: what a bundle is checked for and how a finding fails a run."
tags:
  - check
sources:
  - resource: /intent/okf-go.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# check

Rests on [the intent](../intent/okf-go.md).

## Governed paths

```yaml
paths:
  - bundle/**
  - check/**
  - cmd/okf-go/**
```

## Requirements

- Conformance: a failure of OKF v0.3 section 11.1 is an error. A Markdown file's frontmatter fails to parse as a YAML mapping, an `index.md` below the bundle root holds frontmatter, or a `log.md` holds frontmatter or a date heading that is not `YYYY-MM-DD`.
- Concepts: a Markdown file without frontmatter or without `type` is no concept, per section 3.2. It is a warning, it needs no index entry, and the rest of the check leaves it alone.
- Guidance: a departure from guidance the specification gives as SHOULD is a warning. Examples are a relative or bundle-relative link that resolves to no file, an index that leaves out a concept or folder beside it, an index entry that differs from the concept's `description`, and a bundle-root `index.md` that declares no `okf_version` as a quoted string.
- Optional fields: a trust, lifecycle, or provenance field is checked when it is present, against OKF v0.3 section 5. A null value, an empty string, and an empty list count as absent (section 11.2).
- Paths: a path field (section 6.2) that resolves inside the bundle to no file is a warning. A `sources` resource that holds whitespace is a scope descriptor and is not checked. A link or path field that resolves outside the bundle root is external and is never read from disk.
- Earlier versions: a bundle that declares `okf_version` 0.2 or earlier, or no version, resolves a bare path field from the bundle root when it names nothing beside its file (section 12.1).
- Extensions: a field the bundle adds of its own is checked when it is present. `attribution` is one.
- Exit: a run exits 1 on an error. With `-strict` it also exits 1 on a warning.
- Output: each finding prints as `path:line: severity: message`, sorted by path and line.
