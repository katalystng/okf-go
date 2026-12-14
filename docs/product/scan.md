---
type: Product Documentation
title: "okf-go scan"
description: "Reference for okf-go scan: its filters, its text and JSON output, and the fields of a listed concept."
summary: "okf-go scan lists a bundle's concepts sorted by ID, each with its type, trust tier, status, freshness, title, and description. Its filters combine with AND, and -json writes the list as a JSON array."
tags:
  - reference
  - scan
sources:
  - resource: /spec/scan.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# okf-go scan

```text
okf-go scan [-type t] [-tag t] [-grep text] [-current] [-stale] [-deprecated] [-unverified] [-now time] [-json] <bundle>
```

scan lists the concepts of a bundle, sorted by ID, so a reader picks what to open. The requirements are in [the scan spec](../spec/scan.md).

## Flags

| Flag | Keeps |
|---|---|
| `-type t` | concepts whose `type` is `t`, case-insensitive |
| `-tag t` | concepts with the tag `t`, case-insensitive |
| `-grep text` | concepts whose ID, title, description, or tags hold `text`, case-insensitive |
| `-current` | concepts whose status is `stable` or `draft` |
| `-stale` | concepts that are stale, a malformed `stale_after` included |
| `-deprecated` | concepts whose status is `deprecated` |
| `-unverified` | concepts whose trust tier is `unverified` |

The filters combine with AND. Two more flags shape the output:

| Flag | Effect |
|---|---|
| `-now time` | measures staleness at `time` in place of the current time, in either timestamp form |
| `-json` | writes a JSON array in place of the text |

A `-now` value in neither timestamp form stops the run with exit status 2. [The signals of a concept](cli.md#the-signals-of-a-concept) defines the trust tier, the status, the freshness, and the timestamp forms.

## Text output

Each concept takes two lines. The first holds the ID, the type in brackets, and the signals. The second holds the title and the description, indented. A last line counts the listed concepts and the concepts in the bundle:

```text
$ okf-go scan -now 2026-12-13 bundle
intent  [Intent]  human-reviewed, stable
    Intent: Why the bundle exists.
product/engine  [Product Documentation]  machine-confirmed, stable
    product/engine: The engine.
product/orphan  [Note]  unverified, deprecated, superseded by product/engine
    Orphan
spec/sessions  [Specification]  unverified, draft, stale since 2026-01-01
    Sessions: The session.
4 of 4 concepts
```

The signals are the trust tier and the status, then one of these when it applies:

| Signal | When |
|---|---|
| `fresh until <stale_after>` | the concept is fresh |
| `stale since <stale_after>` | the concept is stale |
| `stale (malformed stale_after "...")` | `stale_after` fails to parse |
| `superseded by <id>` | the concept is deprecated and has a `superseded_by` |

`superseded by` shows the ID of the replacement concept when `superseded_by` resolves to one, and the value as written otherwise. The second line shows the ID in place of a missing title.

## JSON output

`-json` writes an array with one object per listed concept, and no count line:

```text
$ okf-go scan -json -type runbook docs
[
  {
    "id": "runbooks/restart",
    "path": "runbooks/restart.md",
    "type": "Runbook",
    "title": "Restart the API",
    "description": "How to restart the payments API when it stops answering.",
    "tags": [
      "api",
      "restart"
    ],
    "status": "draft",
    "current": true,
    "trust_tier": "unverified",
    "freshness": "stale",
    "stale_after": "2026-06-01"
  }
]
```

| Field | Holds |
|---|---|
| `id` | the concept ID |
| `path` | the file path below the bundle |
| `type`, `title`, `description` | the frontmatter values, or `""` |
| `tags` | the tags, or `[]` |
| `resource` | the `resource` value, when the concept has one |
| `status` | the status, `stable` when absent |
| `current` | `true` for `stable` and `draft` |
| `trust_tier` | `unverified`, `machine-confirmed`, or `human-reviewed` |
| `freshness` | `none`, `fresh`, `stale`, or `malformed` |
| `stale_after` | the `stale_after` value, when the concept has one |
| `superseded_by` | the `superseded_by` value, when the concept has one |
| `replacement` | the ID of the concept `superseded_by` resolves to, on a deprecated concept |

A filter that matches nothing writes `[]`.

## Exit status

scan writes nothing to the bundle and exits 0 whatever it lists. A flag or a bundle it cannot use exits 2.
