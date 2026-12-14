---
type: Product Documentation
title: "okf-go viz"
description: "Reference for okf-go viz: its flags, the page it writes, the graph's nodes, edges, and colors, the page's controls and detail pane, and the -check mode."
summary: "okf-go viz writes one HTML page with a graph of the bundle's concepts, colored by top-level folder, and a detail pane. The page depends on the bundle alone, so a committed page stays current until the bundle changes, and viz -check fails when it differs."
tags:
  - reference
  - viz
sources:
  - resource: /spec/viz.md
attribution:
  derivation: original
  model: "claude-opus-5-5"
  authors:
    - "claude"
---

# okf-go viz

```text
okf-go viz [-o file] [-name name] [-layers a,b,c] [-check] <bundle>
```

viz renders a bundle as one HTML page: a graph of its concepts and a detail pane for the selected one. The requirements are in [the viz spec](../spec/viz.md).

## Flags

| Flag | Default | Effect |
|---|---|---|
| `-o file` | `<bundle>/viz.html` | the page to write, or with `-check` the page to compare |
| `-name name` | the folder's name | the bundle name in the page header and the browser tab |
| `-layers a,b,c` | every layer by name | the top-level folders in color order |
| `-check` | off | writes nothing, and fails when the page differs from a fresh render |

The default name is the name of the bundle folder. When that folder is `docs`, the default is the name of its parent, so `okf-go viz docs` in a checkout named `payments` names the bundle `payments`.

## Output

viz writes the page and prints one line:

```text
$ okf-go viz -layers services,runbooks docs
wrote docs/viz.html: 2 concepts, 1 edges, 28001 bytes
```

The page holds the bundle's data, its own styles, and its own script. It loads three libraries from the jsdelivr CDN: Cytoscape 3.28.1 draws the graph, marked 12.0.0 renders the Markdown, and Mermaid 11.4.1 draws diagrams. A reader needs network access to view it.

The page depends on the bundle alone. Two renders of the same bundle are the same bytes, so a committed page changes only when the bundle does. Staleness depends on the time of viewing, so the page computes it in the browser.

## The graph

- Nodes: each concept is a node, labeled with its title, or its ID when it has no title. A larger body draws a larger node. A Markdown file that is no concept is left out.
- Edges: a relative or bundle-relative link to a concept draws a solid edge. A `sources` entry that names a concept draws a dashed edge. Any other path field that names a concept, such as `superseded_by`, draws a dotted edge. A pair of concepts draws one edge, of the kind found first.
- Layers: a concept's layer is its top-level folder, and a concept at the bundle root is in the layer `(root)`. Each layer takes a color from a palette of ten, in the order `-layers` gives. A layer that `-layers` leaves out follows the listed ones, in name order. A bundle with more than ten layers reuses the colors.
- Signals: a stale concept, a malformed `stale_after` included, draws a dashed red border. A deprecated concept draws faded. [The signals of a concept](cli.md#the-signals-of-a-concept) defines both.

## Controls

The header holds the bundle name, the layer legend, and the controls. The legend, the search, and the filters combine with AND: a concept that fails any of them dims.

| Control | Effect |
|---|---|
| Legend | A click on a layer dims every other layer. A second click clears it. |
| Search box | Finds text in a concept's title, ID, tags, and body, case-insensitive. A strong amber halo marks a hit in the title, ID, or tags, and a faint one marks a hit in the body alone. The count beside the box gives both. |
| Type | keeps one concept type |
| Status | keeps `stable`, `draft`, `deprecated`, or `other`, any value outside those three |
| Trust tier | keeps `unverified`, `machine-confirmed`, or `human-reviewed` |
| Stale only | keeps the stale concepts |
| Layout | arranges the graph as cose (force), concentric, breadth-first, circle, or grid |
| Reset view | fits the whole graph in the frame and clears the selection |

## The detail pane

A click on a node opens its concept in the pane. The pane shows:

- the type, the title, and the ID
- badges for the status, the trust tier, and staleness
- the description, the `summary` when the concept has one, the resource, the tags, `generated`, `verified`, and `sources`
- the `attribution` when the concept has one
- the body, rendered as Markdown

A link in the body to another concept opens that concept in the pane. A `sources` entry that names a concept opens that concept too. A code block marked `mermaid` draws as a diagram. While a search is active, the pane highlights the match in the body.

## -check

`-check` renders the page in memory and compares it with the file on disk. A missing file or any difference prints one line and exits 1:

```text
$ okf-go viz -check docs
docs/viz.html is out of date; run okf-go viz to regenerate it
```

A current page prints nothing and exits 0. `-check` takes the same `-name` and `-layers` as the render that wrote the page, since both change the bytes. [Check a bundle in CI](ci.md) wires it into a build.
