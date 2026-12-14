---
type: Product Documentation
title: "okf-go check"
description: "Reference for okf-go check: its flags, its output, every finding it reports with its severity, and its exit status."
summary: "okf-go check reports OKF v0.3 conformance failures as errors and departures from guidance as warnings, one per line, then a count. It exits 1 on an error, and on a warning too with -strict."
tags:
  - reference
  - check
sources:
  - resource: /spec/check.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# okf-go check

```text
okf-go check [-strict] [-skip-links types] <bundle>
```

check tests a bundle against OKF v0.3. The requirements are in [the check spec](../spec/check.md).

## Flags

| Flag | Default | Effect |
|---|---|---|
| `-strict` | off | A warning fails the run as an error does. |
| `-skip-links types` | `External record` | The concept types whose links go unchecked, comma-separated. `-skip-links ""` checks every link. |

`-skip-links` serves a verbatim copy of a third-party page. The copy keeps the links of its source site, and those links resolve to no file in the bundle.

## Output

Each finding prints on one line, sorted by path and then by line:

```text
path:line: severity: message
```

A finding about a whole file has no line number, as `path: severity: message`. A last line counts the concepts and the findings:

```text
$ okf-go check bundle
product/README.md: warning: the file is no concept: it has no frontmatter
product/index.md: warning: the index leaves out orphan.md
product/index.md:3: warning: the entry for product/engine.md differs from its description
spec/log.md: error: a log.md holds no frontmatter
spec/sessions.md: warning: superseded_by holds a value, and only a deprecated concept takes one
spec/sessions.md: warning: verified[1].at "2026-10-01 10:00" is neither an RFC 3339 date-time with an offset nor a date
spec/sessions.md: warning: sources[2].resource "/nowhere.md" names no file in the bundle
spec/sessions.md:21: warning: the link to missing.md resolves to no file
4 concepts, 1 errors, 7 warnings
```

The output goes to standard output.

## Errors

An error is a failure of OKF v0.3 conformance.

| Finding | Message |
|---|---|
| Frontmatter that fails to parse as a YAML mapping | the parser's reason, such as `the frontmatter is invalid YAML: ...` or `the frontmatter repeats the key "title" on line 4` |
| A frontmatter block with no closing line | `the frontmatter block has no closing --- line` |
| An `index.md` below the bundle root with frontmatter | `an index.md below the bundle root holds no frontmatter` |
| A `log.md` with frontmatter | `a log.md holds no frontmatter` |
| A `##` heading in a `log.md` that is no `YYYY-MM-DD` date | `the log heading "..." is no YYYY-MM-DD date` |

## Warnings

A warning is a departure from guidance the specification gives.

Files and the root index:

| Finding | Message |
|---|---|
| A Markdown file with no frontmatter | `the file is no concept: it has no frontmatter` |
| A Markdown file whose frontmatter has no `type` | `the file is no concept: its frontmatter has no type` |
| A bundle with no `index.md` at its root | `the bundle has no root index.md to declare okf_version` |
| A root `index.md` with no `okf_version` | `the root index.md declares no okf_version` |
| An `okf_version` written as a number | `okf_version 0.3 is unquoted; quote it, as in okf_version: "0.3"` |

Indexes:

| Finding | Message |
|---|---|
| A concept beside an `index.md` that the index leaves out | `the index leaves out <file>` |
| A folder beside an `index.md`, with Markdown below it, that the index leaves out | `the index leaves out the folder <name>/` |
| An entry whose text after ` - ` differs from the concept's `description` | `the entry for <path> differs from its description` |

An index entry is a list item of the form `* [text](target) - description`, with `*` or `-` as the marker. A file that is no concept needs no entry.

Links and path fields:

| Finding | Message |
|---|---|
| A relative or bundle-relative link whose file is absent | `the link to <target> resolves to no file` |
| A path field that names no file in the bundle | `<key> "<value>" names no file in the bundle` |

A link or path field that is a URL, a fragment alone, or a path that resolves outside the bundle root is external, and check leaves it alone. A `sources` resource that holds a space or tab is a scope descriptor, such as `all queries in project X`, and check leaves it alone too. The path fields are `resource`, `superseded_by`, `computation`, `executor.resource`, `attester.resource`, and each `sources[].resource`.

Trust, lifecycle, and provenance fields:

| Finding | Message |
|---|---|
| A `status` outside `draft`, `stable`, and `deprecated` | `status "..." is none of draft, stable, deprecated, so the concept reads as not current` |
| A `superseded_by` on a concept that is not deprecated | `superseded_by holds a value, and only a deprecated concept takes one` |
| A timestamp in neither form | `<key> "..." is neither an RFC 3339 date-time with an offset nor a date` |
| A `generated` with no `by` | `generated holds no by` |
| A `verified` with no event mapping | `verified holds no { by, at } event` |
| A `verified` event without `by` or `at` | `verified event <n> lacks by or at, so it is ignored` |
| A `sources` entry with no `resource` | `source <n> has no resource` |

The timestamp keys are `generated.at`, `verified[].at`, `stale_after`, `sources[].last_modified`, and the `from` and `to` of `usage_window`, at the top level and in a `sources` entry. [The signals of a concept](cli.md#the-signals-of-a-concept) gives the two timestamp forms.

A key whose value is null, an empty string, or an empty list counts as absent.

The `attribution` extension, when a concept has it:

| Finding | Message |
|---|---|
| `attribution` that is no mapping | `attribution is not a mapping` |
| A `derivation` outside the five values | `attribution.derivation "..." is none of original, quoted, paraphrased, inferred, revised` |
| No `authors`, or an empty list | `attribution.authors lists no author` |
| `contributors` that is no list | `attribution.contributors is not a list` |

## Bundles that declare OKF v0.2

A bundle whose root `index.md` declares `okf_version` 0.2 or earlier, or no version, reads with the fallbacks OKF v0.3 gives for it. A path field without a leading `/` that names nothing beside its file resolves from the bundle root. [Move a bundle to OKF v0.3](migrate.md) shows the change.

## Exit status

check exits 1 when it reports an error, and with `-strict` when it reports a warning. Otherwise it exits 0. [Exit statuses](cli.md#exit-statuses) covers status 2.
