---
type: Product Documentation
title: "Serve a bundle to an agent"
description: "How to give Claude Code or Codex the search, get, and scan tools over a repository's bundle with okf-go mcp."
summary: "Commit a .mcp.json that starts okf-go mcp docs, approve it once in Claude Code, and allow mcp__okf in the project settings. Codex takes the same server in its config.toml."
tags:
  - how-to
  - mcp
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# Serve a bundle to an agent

`okf-go mcp` gives an agent three tools over a repository's docs: `search` to find concepts, `get` to read one with its links, and `scan` to list them. This guide adds the server to Claude Code and to Codex for a bundle in `docs/`. [okf-go mcp](mcp.md) states the tools and their arguments.

The client starts the server from the directory the session runs in. The server finds `docs` from any subdirectory of the repository, so one entry serves every session in it.

## Claude Code

Commit a `.mcp.json` at the repository root:

```json
{
  "mcpServers": {
    "okf": {
      "command": "okf-go",
      "args": ["mcp", "docs"]
    }
  }
}
```

The same entry from the command line:

```sh
claude mcp add --scope project okf -- okf-go mcp docs
```

Everyone who opens the repository gets the server after approving it once. Claude Code names the tools `mcp__okf__search`, `mcp__okf__get`, and `mcp__okf__scan`. To allow all three without a prompt, add the permission rule `mcp__okf` to `.claude/settings.json`:

```json
{
  "permissions": {
    "allow": ["mcp__okf"]
  }
}
```

## Codex

Add the server to `~/.codex/config.toml`, or to `.codex/config.toml` in a trusted project:

```toml
[mcp_servers.okf]
command = "okf-go"
args = ["mcp", "docs"]
```

## Run the pinned version

In a repository that pins okf-go as a Go tool, start the server through `go tool`, so the agent runs the version in `go.mod`:

```json
{
  "mcpServers": {
    "okf": {
      "command": "go",
      "args": ["tool", "okf-go", "mcp", "docs"]
    }
  }
}
```

## Confirm it works

Ask the agent a question the docs answer, such as "what does the check spec require?". The agent calls `search`, then `get` on the best hit. An edit to a file under `docs/` shows in the next tool call, with no restart.

When the server fails to start, run its command in a terminal from the same directory. A path it cannot find prints the reason and exits:

```text
okf-go: no bundle directory at docs, from the working directory /home/me/src/app or a parent up to its repository root
```
