---
type: Product Documentation
title: "okf-go mcp"
description: "Reference for okf-go mcp: how the server finds its bundle, the instructions it gives a client, its three tools with their arguments and results, and when it reloads."
summary: "okf-go mcp serves one bundle over MCP on stdin and stdout with three read-only tools: search, get, and scan. It finds a relative bundle path from any subdirectory of the repository and reloads the bundle when a Markdown file changes."
tags:
  - reference
  - mcp
sources:
  - resource: /spec/mcp.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# okf-go mcp

```text
okf-go mcp <bundle>
```

mcp serves one bundle to a client of the Model Context Protocol (MCP). The requirements are in [the mcp spec](../spec/mcp.md). [Serve a bundle to an agent](serve-mcp.md) shows the client setup.

## Transport

The server speaks MCP over standard input and standard output. The client starts `okf-go mcp` as a child process, and the server runs until the client closes its input. The server takes no flags.

## Bundle path

An absolute bundle path is used as written. A relative path resolves from the working directory the client starts the server in. When it names no directory there, the server tries each parent directory in turn and stops at the first one that holds `.git`. So `okf-go mcp docs` finds the repository's `docs` from any subdirectory.

A path that resolves nowhere stops the server with exit status 2:

```text
okf-go: no bundle directory at docs, from the working directory /home/me/src/app/web or a parent up to its repository root
```

## Server information

The server reports its name as `okf-go` and its version as the module version the build recorded. A release binary records its tag, such as `v0.7.0`. A build from a git checkout records a pseudo-version, such as `v0.7.1-0.20261214021506-2642b79f60fe`. A build with no version information reports `(devel)`. With a Go toolchain, `go version -m $(command -v okf-go)` prints the same version from the shell.

Its instructions tell the client what the bundle holds: the `title` and `description` of the root `index.md` when it has them, and the concept count. They name the three tools and ask the agent to prefer current, fresher, better-verified concepts when two disagree. For the bundle of [Get started](tutorial.md) they read:

```text
This server reads one Open Knowledge Format (OKF) bundle: a repository's docs as Markdown concepts with YAML frontmatter, titled "Payments". The bundle describes itself: The services and runbooks of the payments team. It holds 2 concepts. Find docs with search, read one with get, and list or filter with scan. Each concept carries a trust tier (unverified, machine-confirmed, human-reviewed), a status (stable, draft, deprecated), and a freshness; prefer current, fresher, better-verified concepts when two disagree, and follow a deprecated concept to its replacement.
```

## Tools

Each tool is annotated read-only and idempotent, and works with this bundle alone. Each returns its result as structured content and as the same JSON in a text block.

### search

Ranks concepts for a query, as [okf-go search](search.md) does, with staleness measured at the time of the call.

| Argument | Type | Holds |
|---|---|---|
| `query` | string | the words to find, with phrases in double quotes |
| `limit` | integer | the most hits to return, 10 when absent or 0 |
| `type`, `tag` | string | the scan filters of those names |
| `current`, `stale`, `deprecated`, `unverified` | boolean | the scan filters of those names |

The result is `{"hits": [...]}`, each hit as in [the JSON output of search](search.md#json-output).

### get

Reads one concept.

| Argument | Type | Holds |
|---|---|---|
| `id` | string | the concept ID, such as `spec/check`. A leading `/` and a trailing `.md` are removed. |

The result holds every field of a [scan entry](scan.md#json-output), plus:

| Field | Holds |
|---|---|
| `frontmatter` | the frontmatter as a JSON object |
| `body` | the Markdown after the frontmatter |
| `links_to` | the concepts this one points to, each as `{"id", "title", "kind"}` |
| `linked_from` | the concepts that point to this one, in the same form |

`kind` is `link` for a Markdown link, `source` for a `sources` entry, and `path` for any other path field. A pair of concepts appears once, with the kind found first, and links come before path fields.

For `{"id": "services/api"}` on the bundle of [Get started](tutorial.md):

```json
{
  "body": "\n# API\n\nThe API takes card payments and refunds. When it stops answering, follow\n[the restart runbook](../runbooks/restart.md).\n",
  "current": true,
  "description": "The public payments API.",
  "freshness": "none",
  "frontmatter": {
    "description": "The public payments API.",
    "tags": [
      "api"
    ],
    "title": "API",
    "type": "Service"
  },
  "id": "services/api",
  "linked_from": [],
  "links_to": [
    {
      "id": "runbooks/restart",
      "kind": "link",
      "title": "Restart the API"
    }
  ],
  "path": "services/api.md",
  "status": "stable",
  "tags": [
    "api"
  ],
  "title": "API",
  "trust_tier": "unverified",
  "type": "Service"
}
```

An unknown ID is a tool error that names up to five close IDs, found by searching the words of the ID:

```text
no concept has the ID "runbooks/restrat"; the closest are runbooks/restart, services/api
```

### scan

Lists concepts, as [okf-go scan](scan.md) does, with staleness measured at the time of the call.

| Argument | Type | Holds |
|---|---|---|
| `grep` | string | text to find in the ID, title, description, or tags |
| `type`, `tag` | string | the scan filters of those names |
| `current`, `stale`, `deprecated`, `unverified` | boolean | the scan filters of those names |

The result is `{"concepts": [...], "total": n}`, where `total` counts every concept in the bundle.

## Reloading

Before each tool call, the server compares the path, size, and modification time of every Markdown file in the bundle with its last load. When any differs, or a file came or went, it reloads the bundle and rebuilds the search index. An edit shows in the next call, and the server needs no restart.

## Reading only

The server writes nothing. It reads the files of the bundle alone, under the rules in [The files a command reads](cli.md#the-files-a-command-reads).
