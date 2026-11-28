package renderer

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
)

type Layout string

const (
	LayoutGuest     Layout = "layout-guest"
	LayoutProtected Layout = "layout-protected"
)

type Renderer struct {
	logger *slog.Logger
	base   *template.Template
	pages  map[string]*template.Template
}

func NewRenderer(logger *slog.Logger, fsys fs.FS) (*Renderer, error) {
	funcs := template.FuncMap{}

	base, err := template.New("").Funcs(funcs).ParseFS(fsys, "templates/partials/*.html", "templates/layouts/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse base templates: %w", err)
	}

	files, err := fs.Glob(fsys, "templates/pages/*.html")
	if err != nil {
		return nil, err
	}
	pages := make(map[string]*template.Template, len(files))
	for _, file := range files {
		t, err := base.Clone()
		if err != nil {
			return nil, err
		}
		if _, err := t.ParseFS(fsys, file); err != nil {
			return nil, fmt.Errorf("parse page %s: %w", file, err)
		}
		name := strings.TrimSuffix(path.Base(file), path.Ext(file)) // "pages/home.html" -> "home"
		pages[name] = t
	}

	return &Renderer{logger: logger, base: base, pages: pages}, nil
}

func (r *Renderer) Page(w http.ResponseWriter, status int, layout Layout, page string, data any) {
	t, ok := r.pages[page]
	if !ok {
		r.serverError(w, fmt.Errorf("page %q not found", page))
		return
	}
	r.execute(w, status, t, string(layout), data)
}

func (r *Renderer) Partial(w http.ResponseWriter, status int, name string, data any) {
	r.execute(w, status, r.base, name, data)
}

func (r *Renderer) execute(w http.ResponseWriter, status int, t *template.Template, name string, data any) {
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, data); err != nil {
		r.serverError(w, fmt.Errorf("execute %q: %w", name, err))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		r.logger.Warn("write response", "err", err)
	}
}

func (r *Renderer) serverError(w http.ResponseWriter, err error) {
	r.logger.Error("render", "err", err)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
