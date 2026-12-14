---
type: Product Documentation
title: "Get started"
description: "A tutorial that builds a small bundle from an empty folder, checks it, fixes a finding, lists and searches its concepts, and renders its graph page."
summary: "Write a two-concept bundle for a payments team, run okf-go check and fix the index it reports, then list the concepts with scan, find one with search, and render the graph with viz."
tags:
  - tutorial
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# Get started

In this tutorial you write a small docs bundle for a payments team: one service and one runbook. You check it with okf-go, fix what the check finds, list and search the concepts, and render the bundle as a graph page. It takes about ten minutes.

You need okf-go on your `PATH`. [Install okf-go](install.md) gives the routes.

## 1. Write the bundle

Make a folder for the repository and the docs inside it:

```sh
mkdir -p payments/docs/services payments/docs/runbooks
cd payments
```

Every bundle has an `index.md` at its root. It declares the OKF version and describes the bundle, then lists what the folder holds. Create `docs/index.md`:

```markdown
---
okf_version: "0.3"
title: "Payments"
description: "The services and runbooks of the payments team."
---

# Payments

* [Services](services/index.md) - What each service does.
```

Each folder lists its own contents in an `index.md` too. Create `docs/services/index.md`:

```markdown
# Services

* [API](api.md) - The public payments API.
```

Now the first concept. A concept is a Markdown file whose frontmatter names a `type`. Create `docs/services/api.md`:

```markdown
---
type: Service
title: "API"
description: "The public payments API."
tags:
  - api
---

# API

The API takes card payments and refunds. When it stops answering, follow
[the restart runbook](../runbooks/restart.md).
```

The second concept is a runbook. It is a draft, and its `stale_after` date says it is due for review. Create `docs/runbooks/restart.md`:

```markdown
---
type: Runbook
title: "Restart the API"
description: "How to restart the payments API when it stops answering."
status: draft
stale_after: 2026-06-01
tags:
  - api
  - restart
---

# Restart the API

Drain the load balancer, restart the pods, and watch the error rate.
```

## 2. Check it

```text
$ okf-go check docs
index.md: warning: the index leaves out the folder runbooks/
2 concepts, 0 errors, 1 warnings
```

The root index lists `services/` and leaves out `runbooks/`, so a reader who walks from the root finds the API alone. The finding is a warning, so the run still passes:

```text
$ echo $?
0
```

Add `-strict`, as CI does, and the same warning fails the run:

```text
$ okf-go check -strict docs
index.md: warning: the index leaves out the folder runbooks/
2 concepts, 0 errors, 1 warnings
```

## 3. Fix the finding

Add the folder to the root index. Append this line to `docs/index.md`:

```markdown
* [Runbooks](runbooks/index.md) - How to operate each service.
```

Give the folder its own index. Create `docs/runbooks/index.md`:

```markdown
# Runbooks

* [Restart the API](restart.md) - How to restart the payments API when it stops answering.
```

The text after ` - ` repeats the concept's `description`, and the check compares the two. Check again:

```text
$ okf-go check -strict docs
2 concepts, 0 errors, 0 warnings
```

The bundle is clean.

## 4. List the concepts

```text
$ okf-go scan docs
runbooks/restart  [Runbook]  unverified, draft, stale since 2026-06-01
    Restart the API: How to restart the payments API when it stops answering.
services/api  [Service]  unverified, stable
    API: The public payments API.
2 of 2 concepts
```

Each concept shows its ID, its type, and three signals. Both are `unverified`, since no one has recorded a review. The API is `stable`, the status a concept takes when it names none. The runbook is a `draft`, and its review date has passed.

A filter narrows the list. Find what needs review:

```text
$ okf-go scan -stale docs
runbooks/restart  [Runbook]  unverified, draft, stale since 2026-06-01
    Restart the API: How to restart the payments API when it stops answering.
1 of 2 concepts
```

## 5. Search for an answer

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

The runbook ranks first, since `restart` is in its title. The API ranks second, with the word only in its body. The last line of each hit is the text around the match.

Quote a phrase to require it as written:

```text
$ okf-go search docs '"card payments"'
services/api  [Service]  unverified, stable  (1.06)
    API: The public payments API.
    API The API takes card payments and refunds. When it stops answering, follow the restart runbook.
1 hits in 2 concepts
```

## 6. Render the graph

```text
$ okf-go viz -layers services,runbooks docs
wrote docs/viz.html: 2 concepts, 1 edges, 28001 bytes
```

Open `docs/viz.html` in a browser. Each concept is a node, colored by its top-level folder in the order `-layers` gives, and the link from the API to the runbook is an edge. The runbook has a dashed red border because it is stale. Click a node to read its concept in the detail pane. The byte count depends on the okf-go version.

## Next steps

- [Check a bundle in CI](ci.md) keeps the bundle clean and the page current on every pull request.
- [Serve a bundle to an agent](serve-mcp.md) gives Claude Code or Codex these docs as tools.
- [How okf-go reads a bundle](concepts.md) explains the signals and the graph.
- [Command line](cli.md) and the pages it links state every flag and output.
