# go-html-renderer

A small Go library for rendering server-side HTML pages with layouts and partials. It is built on `html/template` and has no dependencies outside the standard library.

> [!WARNING]
> **Alpha software.** This package is at an early stage. Its API may change in breaking ways between `v0.x` releases. Don't use it in production systems.

## Installation

```sh
go get github.com/jl54/go-html-renderer@latest
```

You need Go 1.26.5 or newer.

## Template layout

The renderer reads templates from an `fs.FS`, usually an `embed.FS`. It expects this directory structure:

```
templates/
  layouts/*.html    # page skeletons, e.g. "layout-guest"
  partials/*.html   # reusable fragments
  pages/*.html      # one file per page
```

- Every file in `layouts/` and `partials/` is parsed into one shared base set.
- Each file in `pages/` is parsed into **its own copy** of that base set. Different pages can therefore define the same block names (for example `content`) without clashing.
- A page's name is its file name without the extension: `pages/home.html` becomes `"home"`.

All templates are parsed once, when you call `NewRenderer`. A syntax error in any of them makes `NewRenderer` return an error.

### Example templates

`templates/layouts/guest.html`:

```html
{{define "layout-guest"}}
<!doctype html>
<html>
  <head><title>{{template "title" .}}</title></head>
  <body>
    {{template "nav" .}}
    <main>{{template "content" .}}</main>
  </body>
</html>
{{end}}
```

`templates/partials/nav.html`:

```html
{{define "nav"}}<nav><a href="/">Home</a></nav>{{end}}
```

`templates/pages/home.html`:

```html
{{define "title"}}Home{{end}}
{{define "content"}}<h1>Hello, {{.Name}}!</h1>{{end}}
```

## Usage

```go
package main

import (
	"embed"
	"log"
	"log/slog"
	"net/http"

	renderer "github.com/jl54/go-html-renderer"
)

//go:embed templates
var templatesFS embed.FS

func main() {
	r, err := renderer.NewRenderer(slog.Default(), templatesFS)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, req *http.Request) {
		r.Page(w, http.StatusOK, renderer.LayoutGuest, "home", map[string]any{"Name": "World"})
	})

	// Render one partial on its own, e.g. as a response to an HTMX request.
	http.HandleFunc("GET /nav", func(w http.ResponseWriter, req *http.Request) {
		r.Partial(w, http.StatusOK, "nav", nil)
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

### Layouts

`Page` executes the **layout** template inside the page's template set, and the layout pulls in the page's blocks. The package defines two constants:

- `renderer.LayoutGuest` (`"layout-guest"`)
- `renderer.LayoutProtected` (`"layout-protected"`)

You can use any other layout by converting its name, for example `renderer.Layout("layout-admin")`. A layout file must `{{define}}` that exact name.

### Partials

`Partial` executes a template from the shared base set (layouts and partials). It cannot see blocks that are defined in page files.

## Behaviour

- **Buffered output.** Each template renders into a buffer before anything is written to the response. If rendering fails, the client gets a clean `500 Internal Server Error` instead of a half-written page.
- **Errors.** Rendering errors are logged through the `*slog.Logger` you passed in. These include a template failing to execute and an unknown page name. The logger must not be nil.
- **Content type.** Successful responses are sent with `Content-Type: text/html; charset=utf-8`.
