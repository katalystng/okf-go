---
type: Product Documentation
title: "okf-go search"
description: "Reference for okf-go search: the query syntax, how hits rank, the filters, and the text and JSON output."
summary: "okf-go search ranks a bundle's concepts for a query with BM25F, weighting the title most. Terms match case-insensitively and inflected forms match through the Snowball English stemmer, a quoted phrase must appear as written, and each hit shows its signals, score, and a snippet."
tags:
  - reference
  - search
sources:
  - resource: /spec/search.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# okf-go search

```text
okf-go search [-limit n] [-type t] [-tag t] [-current] [-stale] [-deprecated] [-unverified] [-json] <bundle> <query>
```

search ranks the concepts of a bundle for a query, best first. The requirements are in [the search spec](../spec/search.md). The search tool of [okf-go mcp](mcp.md) runs the same engine.

Every argument after the bundle that is no flag is a word of the query, and a flag can stand anywhere among them. `okf-go search docs restart -limit 1` searches for `restart` and shows one hit. `--` ends the flags, so `okf-go search docs -- -limit` searches for the word `limit`.

## Query

- A term is a run of letters and digits. Every other character separates terms, so `stale_after` is the two terms `stale` and `after`.
- A term of one character is dropped.
- Matching ignores case.
- Each term passes through the [Snowball English stemmer](https://snowballstem.org/algorithms/english/stemmer.html), also called Porter2, which reduces a word to a stem that its inflected forms share. A plural finds its singular: `specs` finds `spec`, `indexes` finds `index`, and `entries` finds `entry`. Other endings reduce too, so `configured`, `configuring`, and `configuration` find each other. The index and the query share the stemmer, and a phrase matches the words unstemmed.
- A phrase in double quotes, such as `"card payments"`, keeps only the concepts that hold those words in that order. Punctuation between the words is ignored, so `"stale after"` matches `stale_after`. The words of a phrase count as terms for the score.
- A concept needs at least one query term to rank. A query with no term returns no hits.

Quote a phrase for the shell as well, as `okf-go search docs '"card payments"'`.

## What a search reads

Each concept is indexed by five fields, each with a weight:

| Field | Weight |
|---|---|
| title | 3 |
| ID | 2 |
| description | 2 |
| tags | 2 |
| body | 1 |

The body is read as plain text. A link keeps its text and drops its URL, so a word found only in a URL is no hit. Reference definitions, autolinks, and HTML tags drop out. Code keeps its text, backticks and underscores included.

## Ranking

The score is BM25F, the field-weighted form of BM25, with k1 of 1.2 and b of 0.75. A term found in a rarer concept scores higher, and a longer concept scores lower for the same count. Hits with the same score sort by ID.

## Flags

| Flag | Effect |
|---|---|
| `-limit n` | shows at most `n` hits. The default is 10, and a value of 0 or less means 10. |
| `-json` | writes a JSON array in place of the text |

`-type`, `-tag`, `-current`, `-stale`, `-deprecated`, and `-unverified` narrow the hits as they narrow [okf-go scan](scan.md). search has no `-grep` and no `-now`, and it measures staleness at the current time.

## Text output

Each hit prints the scan lines of its concept, with the score in parentheses, then a snippet. A last line counts the hits and the concepts in the bundle:

```text
$ okf-go search docs restart
runbooks/restart  [Runbook]  unverified, draft, stale since 2026-06-01  (0.36)
    Restart the API: How to restart the payments API when it stops answering.
    Restart the API Drain the load balancer, restart the pods, and watch the error rate.
services/api  [Service]  unverified, stable  (0.20)
    API: The public payments API.
    …payments and refunds. When it stops answering, follow the restart runbook.
2 hits in 2 concepts
```

The snippet is about 200 characters of the body around the densest cluster of query terms, cut at whole words. An ellipsis marks each cut end. When the body holds no query term, the snippet is the description.

A query that matches nothing prints `0 hits in <n> concepts` and exits 0.

## JSON output

`-json` writes an array of hits, and no count line. A hit holds every field of a [scan entry](scan.md#json-output), plus three:

| Field | Holds |
|---|---|
| `score` | the BM25F score, rounded to three decimals |
| `matched` | the fields that hold a query term, from `title`, `id`, `description`, `tags`, and `body` |
| `snippet` | the snippet the text output shows |

```text
$ okf-go search -json -limit 1 docs restart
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
    "stale_after": "2026-06-01",
    "score": 0.356,
    "matched": [
      "title",
      "id",
      "description",
      "tags",
      "body"
    ],
    "snippet": "Restart the API Drain the load balancer, restart the pods, and watch the error rate."
  }
]
```
