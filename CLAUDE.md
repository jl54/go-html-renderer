# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

A small Go library for rendering server-side HTML with `html/template`. It uses only the standard library, with no external dependencies. It's published as the module `github.com/jl54/go-html-renderer`. The package lives at the repo root (`package renderer`), so consumers import the module path directly. The package is alpha and tagged v0.x, so breaking API changes are allowed. See README.md for consumer-facing usage docs, and keep it in sync with any API changes.

## Commands

```sh
go build ./...
go vet ./...
go test ./...                    # no tests exist yet
go test -run TestName -v .       # single test
```

Releases are git tags in semver form (`v0.x.y`). Never move or delete a tag that has been pushed: the Go module proxy caches it.

## Architecture

`Renderer` (`renderer.go`) parses templates from an `fs.FS` once at construction time. The FS is usually an `embed.FS` supplied by the consuming app. It expects this layout:

```
templates/
  layouts/*.html    # parsed into the shared base set
  partials/*.html   # parsed into the shared base set
  pages/*.html      # each one is parsed into its own clone of the base set
```

Things you need to know before changing it:

- **Each page gets its own template set.** `NewRenderer` clones the base set (layouts + partials) once per page file. Pages can then define the same block names (for example `{{define "content"}}`) without colliding. Pages are keyed by file name without the extension (`pages/home.html` becomes `"home"`).
- **`Page` runs the layout, not the page.** `Page(w, status, layout, page, data)` looks up the page's template set and executes the template named by `layout`. The predefined constants are `"layout-guest"` and `"layout-protected"`, and any `Layout("name")` value works too. Layout files have to `{{define}}` the name they're called by, and they pull in page blocks via `{{template "..." .}}`.
- **`Partial` uses only the base set.** It can't see blocks defined in pages, which makes it the right call for HTMX-style fragment responses.
- **Output is buffered.** Templates render into a buffer before any headers are written. A template error therefore produces a clean 500 (logged through `slog`) instead of a half-written response.
- The `template.FuncMap` in `NewRenderer` is where custom template functions get registered. It has to be set before parsing, and consumers can't configure it yet.
