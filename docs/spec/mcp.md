---
type: Specification
title: "mcp"
description: "The requirements for okf-go mcp: the local MCP server that gives an agent scan, get, and search over a bundle."
tags:
  - mcp
sources:
  - resource: /intent/okf-go.md
  - resource: /spec/scan.md
  - resource: /spec/search.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# mcp

Rests on [the intent](../intent/okf-go.md). `okf-go mcp <bundle>` serves one bundle to any client of the Model Context Protocol, so an agent in a repository finds and reads its docs through tools.

## Governed paths

```yaml
paths:
  - mcpserver/**
  - cmd/okf-go/**
```

## Requirements

- Transport: the server speaks MCP over stdin and stdout. The client starts it as a child process, and it lives as long as the client's session.
- Bundle path: a relative bundle path that names no directory in the working directory the client chose resolves against each parent in turn, up to the first that holds `.git`, so `okf-go mcp docs` finds a repository's bundle from any subdirectory. A path that resolves nowhere stops the server with an error that names the working directory.
- Instructions: the server's instructions name the bundle, its `title` and `description` when the root `index.md` holds them (OKF v0.3 section 8.1), and its concept count, so an agent knows what the bundle covers.
- scan tool: lists concepts with the filters and fields of [scan](scan.md).
- search tool: ranks concepts for a query, as [search](search.md) states.
- get tool: returns one concept by ID: its frontmatter, body, trust tier, status, freshness, the concepts its links and path fields resolve to, and the concepts that link to it. An unknown ID is a tool error that names the closest IDs.
- Freshness of the index: each call compares the size and modification time of the bundle's Markdown files with the last load, and reloads the bundle when they differ, so an edit shows in the next call.
- Reading only: the server writes nothing, and it reads nothing outside the bundle root (section 6).
