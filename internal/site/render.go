package site

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sync"
	"time"
)

//go:embed templates/*.html assets/*
var embeddedFS embed.FS

type pageData struct {
	Config     Config
	AllLinks   []Link
	OGImageURL string
	Year       int
}

var funcMap = template.FuncMap{
	"iconSVG": IconSVG,
}

var templates = sync.OnceValue(func() *template.Template {
	return template.Must(template.New("").Funcs(funcMap).ParseFS(embeddedFS, "templates/*.html"))
})

// RenderIndex renders index.html bytes from cfg and the provided copyright year.
func RenderIndex(cfg Config, year int) ([]byte, error) {
	return renderTemplate("index.html", cfg, year)
}

// RenderNotFound renders 404.html bytes from cfg and the provided copyright year.
func RenderNotFound(cfg Config, year int) ([]byte, error) {
	return renderTemplate("404.html", cfg, year)
}

func renderTemplate(name string, cfg Config, year int) ([]byte, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	data := pageData{
		Config:     cfg,
		AllLinks:   cfg.AllLinks(),
		OGImageURL: cfg.OGImageURL(),
		Year:       year,
	}
	var buf bytes.Buffer
	if err := templates().ExecuteTemplate(&buf, name, data); err != nil {
		return nil, fmt.Errorf("execute template %s: %w", name, err)
	}
	return buf.Bytes(), nil
}

// Build generates the complete static GitHub Pages bundle inside outDir.
func Build(cfg Config, outDir string) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	year := time.Now().Year()

	indexHTML, err := RenderIndex(cfg, year)
	if err != nil {
		return err
	}
	notFoundHTML, err := RenderNotFound(cfg, year)
	if err != nil {
		return err
	}

	assetsOutDir := filepath.Join(outDir, "assets")
	if err := os.MkdirAll(assetsOutDir, 0o755); err != nil {
		return fmt.Errorf("create assets output directory: %w", err)
	}

	staticFiles := []struct {
		path    string
		content []byte
	}{
		{filepath.Join(outDir, "index.html"), indexHTML},
		{filepath.Join(outDir, "404.html"), notFoundHTML},
		{filepath.Join(outDir, "robots.txt"), []byte("User-agent: *\nAllow: /\n")},
		{filepath.Join(outDir, ".nojekyll"), nil},
	}
	for _, f := range staticFiles {
		if err := os.WriteFile(f.path, f.content, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", f.path, err)
		}
	}

	entries, err := fs.ReadDir(embeddedFS, "assets")
	if err != nil {
		return fmt.Errorf("read embedded assets: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		raw, err := fs.ReadFile(embeddedFS, path.Join("assets", entry.Name()))
		if err != nil {
			return fmt.Errorf("read embedded asset %s: %w", entry.Name(), err)
		}
		dst := filepath.Join(assetsOutDir, entry.Name())
		if err := os.WriteFile(dst, raw, 0o644); err != nil {
			return fmt.Errorf("write asset %s: %w", dst, err)
		}
	}

	return nil
}

// NewHandler returns an HTTP handler that serves the rendered site and embedded assets.
func NewHandler(cfg Config) (http.Handler, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	year := time.Now().Year()
	indexHTML, err := RenderIndex(cfg, year)
	if err != nil {
		return nil, err
	}
	notFoundHTML, err := RenderNotFound(cfg, year)
	if err != nil {
		return nil, err
	}
	assetsSub, err := fs.Sub(embeddedFS, "assets")
	if err != nil {
		return nil, fmt.Errorf("create assets sub-FS: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexHTML)
	})
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServerFS(assetsSub)))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write(notFoundHTML)
	})

	return mux, nil
}
