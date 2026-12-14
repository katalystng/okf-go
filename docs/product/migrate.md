---
type: Product Documentation
title: "Move a bundle to OKF v0.3"
description: "How to move a bundle that declares OKF v0.2, or no version, to v0.3: declare the version, fix the path fields check reports, and regenerate the viz page."
summary: "Set okf_version to \"0.3\" in the root index.md, run check -strict, and add a leading / to each path field it reports as naming no file. Then regenerate the viz page."
tags:
  - how-to
  - migration
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# Move a bundle to OKF v0.3

okf-go reads a bundle that declares `okf_version` 0.2 or earlier, or no version, with the fallbacks v0.3 gives for it. The one that matters in practice covers path fields. Under v0.2, a path field such as `resource: intent/purpose.md` resolves from the bundle root. Under v0.3 it resolves from the file's folder, and a path from the root starts with `/`.

## 1. Check the bundle as it stands

```sh
okf-go check -strict docs
```

Fix any finding first, so the findings in step 3 come from the move alone.

## 2. Declare v0.3

In the root `index.md`, set the version as a quoted string:

```yaml
---
okf_version: "0.3"
title: "Example"
description: "An example bundle."
---
```

A number in place of the string draws a warning:

```text
index.md: warning: okf_version 0.3 is unquoted; quote it, as in okf_version: "0.3"
```

## 3. Fix the path fields

Run the check again:

```text
$ okf-go check -strict docs
spec/engine.md: warning: sources[1].resource "intent/purpose.md" names no file in the bundle
2 concepts, 0 errors, 1 warnings
```

Each such finding is a bare path that v0.2 resolved from the root. Add a leading `/`:

```yaml
sources:
  - resource: /intent/purpose.md
```

A path field that names a file beside its own file stays as written. Markdown links in the body resolve the same way under both versions and need no change.

```text
$ okf-go check -strict docs
2 concepts, 0 errors, 0 warnings
```

## 4. Regenerate the page

When the repository commits a viz page, render it again, since the page holds the frontmatter of each concept that step 3 changed:

```sh
okf-go viz docs
```

Use the same `-layers` and `-name` as the repository's `docs-viz` target. [Check a bundle in CI](ci.md) shows that target.
