---
type: Product Documentation
title: "Command line"
description: "Reference for what every okf-go command shares: the invocation, flag order, help, exit statuses, the files a command reads, the signals of a concept, and what the build leaves out."
summary: "okf-go takes a command, then a bundle directory and its flags in any order. It exits 0 on success, 1 when a check fails, and 2 on a usage error. It reads every Markdown file below the bundle, and each concept carries a trust tier, a status, and a freshness."
tags:
  - reference
  - cli
sources:
  - resource: /spec/check.md
  - resource: /spec/scan.md
  - resource: /spec/search.md
  - resource: /spec/mcp.md
  - resource: /spec/viz.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# Command line

okf-go is one binary with five commands. Each command has its own reference page.

| Command | Does | Reference |
|---|---|---|
| `check` | checks a bundle for conformance and guidance | [okf-go check](check.md) |
| `scan` | lists the concepts with their signals | [okf-go scan](scan.md) |
| `search` | ranks the concepts for a query | [okf-go search](search.md) |
| `mcp` | serves a bundle to an agent over MCP | [okf-go mcp](mcp.md) |
| `viz` | renders a bundle as one HTML page | [okf-go viz](viz.md) |

## Invocation

```text
okf-go <command> [flags] <bundle>
okf-go search [flags] <bundle> <query>
```

The bundle is a directory, such as `docs`. A relative path resolves from the working directory. The `mcp` command also tries each parent directory, as [okf-go mcp](mcp.md) states.

## Flag order

A flag can stand before or after the bundle, and for `search` after the query too. `okf-go check docs -strict` and `okf-go check -strict docs` run the same check.

- `check`, `scan`, `mcp`, and `viz` take one argument that is no flag, the bundle. A second one stops the run with `okf-go: name one bundle directory` and exit status 2.
- `search` takes the bundle, then the words of the query. `okf-go search docs restart -limit 1` searches for `restart` and shows one hit.
- `--` ends the flags, and every argument after it is no flag. `okf-go search docs -- -limit` searches for the word `limit`. A flag whose value is `--` takes it after `=`, as `-grep=--`.

A flag takes one dash or two, as `-json` or `--json`. A flag with a value takes it as the next argument or after `=`, as `-limit 3` or `-limit=3`.

## Help

`okf-go -h`, `okf-go --help`, and `okf-go help` print the usage of every command to standard output and exit 0:

```text
$ okf-go -h
usage:
  okf-go check [-strict] [-skip-links types] <bundle>
  okf-go scan [-type t] [-tag t] [-grep text] [-current] [-stale] [-deprecated] [-unverified] [-now time] [-json] <bundle>
  okf-go search [-limit n] [-type t] [-tag t] [-current] [-stale] [-deprecated] [-unverified] [-json] <bundle> <query>
  okf-go mcp <bundle>
  okf-go viz [-o file] [-name name] [-layers a,b,c] [-check] <bundle>
```

`okf-go <command> -h` prints that command's usage line and its flags with their defaults to standard output and exits 0:

```text
$ okf-go check -h
usage:
  okf-go check [-strict] [-skip-links types] <bundle>
  -skip-links string
    	the concept types whose links are not checked, comma-separated; empty checks every link (default "External record")
  -strict
    	fail on a warning too
```

An unknown flag or a flag value the command cannot parse prints the same help to standard error, then a line that starts with `okf-go:` and names the flag, and exits 2.

## Exit statuses

| Status | Meaning |
|---|---|
| 0 | The command ran and found nothing that fails it. |
| 1 | The command ran and reported a failure: a check finding that fails the run, or a viz page that is out of date. |
| 2 | The command stopped before its work: an unknown command or flag, a missing bundle argument, a flag value it cannot parse, or a bundle it cannot read. A line on standard error that starts with `okf-go:` names the reason. |

`scan` and `search` exit 0 whatever they list.

## The files a command reads

A command walks the bundle directory and reads each file whose name ends in `.md`.

- A folder or file whose name starts with a dot is skipped, such as `.git` or `.drafts`.
- A symbolic link is followed when it leads to a regular file inside the bundle. A link that leads out of the bundle is skipped.
- `index.md` and `log.md` are reserved files. They list and record, and they are no concepts.
- A file whose frontmatter fails to parse as a YAML mapping is invalid. A repeated key and a block with no closing `---` line count as failures.
- A file with no frontmatter, or with frontmatter and no `type`, is no concept. A `README.md` is the common case.
- Every other Markdown file is a concept. Its ID is its path below the bundle without `.md`, such as `spec/check` for `spec/check.md`.

`check` reports the invalid files and the files that are no concepts. `scan`, `search`, `mcp`, and `viz` work with the concepts alone. [How okf-go reads a bundle](concepts.md) explains the model.

## The signals of a concept

`scan`, `search`, `mcp`, and `viz` show three signals for each concept, computed the same way in each command.

Trust tier, from the `verified` events of the concept:

| Tier | When |
|---|---|
| `human-reviewed` | a current event has a `by` that starts with `human:` |
| `machine-confirmed` | a current event has any other `by` |
| `unverified` | the concept has no current event |

An event is current when its `at` is at or after `generated.at`, or when the concept has no `generated.at`. An event without `by`, or with an `at` that fails to parse, counts for nothing.

Status, from `status`. An absent status reads as `stable`. `stable` and `draft` are current, and the `-current` filter keeps those two. `deprecated` and any other value fall outside it.

Freshness, from `stale_after`:

| Freshness | When |
|---|---|
| `none` | the concept has no `stale_after` |
| `fresh` | the time of the run is before `stale_after` |
| `stale` | the time of the run is at or after `stale_after` |
| `malformed` | `stale_after` fails to parse, and the concept counts as stale |

A timestamp takes one of two forms: an RFC 3339 date-time with an offset, such as `2026-06-01T09:00:00Z`, or a date alone, such as `2026-06-01`, which means the start of that day in UTC.

## What the build leaves out

- okf-go has no version command or flag. The version shows in the server information that `okf-go mcp` gives a client, and with a Go toolchain, `go version -m $(command -v okf-go)` prints it from the shell.
- okf-go reads no configuration file. Every option is a flag.
- `check` reports findings and changes no file. It has no fix mode.
- `check` resolves the path fields `computation`, `executor.resource`, and `attester.resource` like any other path field. It runs no computation and checks no attestation.
- Each command reads one bundle per run.
- The `search` index lives in memory and is built on each run. The `mcp` server keeps it for its session.
- The page that `viz` writes loads its graph, Markdown, and diagram libraries from a CDN, so a reader needs network access to view it.
- Releases carry binaries for macOS and Linux on amd64 and arm64. Windows has no release binary, and `go install` builds one there.
