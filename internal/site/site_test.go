package site_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golangkorea/social/internal/site"
)

var expectedSocialURLs = []string{
	"https://www.facebook.com/gdggo",
	"https://www.instagram.com/golang.korea/",
	"https://www.threads.com/@golang.korea?hl=ko",
	"https://x.com/GolangKorea",
	"https://app.slack.com/t/golang-korea/join/Hc9Cghwdb6p",
	"https://github.com/golangkorea",
	"https://www.linkedin.com/company/gdg-golang-korea/",
	"https://www.linkedin.com/groups/14515625/",
	"https://discord.gg/v75QvczKCh",
}

func TestLoadProjectConfig(t *testing.T) {
	cfgPath := filepath.Join("..", "..", "data", "site.json")
	cfg, err := site.LoadFile(cfgPath)
	if err != nil {
		t.Fatalf("LoadFile(%q) error = %v", cfgPath, err)
	}

	links := cfg.AllLinks()
	if got, want := len(links), len(expectedSocialURLs); got != want {
		t.Fatalf("len(AllLinks()) = %d, want %d", got, want)
	}

	gotSet := make(map[string]bool, len(links))
	for _, l := range links {
		gotSet[l.URL] = true
	}
	for _, wantURL := range expectedSocialURLs {
		if !gotSet[wantURL] {
			t.Errorf("missing expected URL %q in data/site.json", wantURL)
		}
	}
}

func TestValidateRejectsInvalidLinks(t *testing.T) {
	baseCfg := func() site.Config {
		return site.Config{
			BaseURL: "https://golangkorea.github.io/social/",
			Profile: site.Profile{Name: "GDG Golang Korea"},
			Sections: []site.Section{
				{
					ID:     "test",
					Title:  "Test",
					Accent: "cyan",
					Links: []site.Link{
						{Title: "GitHub", URL: "https://github.com/golangkorea", Icon: "github"},
					},
				},
			},
		}
	}

	tests := []struct {
		name   string
		mutate func(*site.Config)
	}{
		{
			name: "javascript scheme",
			mutate: func(c *site.Config) {
				c.Sections[0].Links[0].URL = "javascript:alert(1)"
			},
		},
		{
			name: "missing host",
			mutate: func(c *site.Config) {
				c.Sections[0].Links[0].URL = "https:///path-only"
			},
		},
		{
			name: "empty title",
			mutate: func(c *site.Config) {
				c.Sections[0].Links[0].Title = "   "
			},
		},
		{
			name: "unknown icon",
			mutate: func(c *site.Config) {
				c.Sections[0].Links[0].Icon = "myspace"
			},
		},
		{
			name: "invalid accent",
			mutate: func(c *site.Config) {
				c.Sections[0].Accent = "purple"
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := baseCfg()
			tc.mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected Validate() error for %s, got nil", tc.name)
			}
		})
	}
}

func TestBuildOutput(t *testing.T) {
	cfgPath := filepath.Join("..", "..", "data", "site.json")
	cfg, err := site.LoadFile(cfgPath)
	if err != nil {
		t.Fatalf("LoadFile error = %v", err)
	}

	outDir := t.TempDir()
	if err := site.Build(cfg, outDir); err != nil {
		t.Fatalf("Build error = %v", err)
	}

	for _, rel := range []string{"index.html", "404.html", "robots.txt", ".nojekyll", filepath.Join("assets", "gopher.png")} {
		p := filepath.Join(outDir, rel)
		info, err := os.Stat(p)
		if err != nil {
			t.Fatalf("expected %s to exist: %v", p, err)
		}
		if rel != ".nojekyll" && info.Size() == 0 {
			t.Fatalf("expected %s to be non-empty", p)
		}
	}

	rawHTML, err := os.ReadFile(filepath.Join(outDir, "index.html"))
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	htmlStr := string(rawHTML)

	for _, wantURL := range expectedSocialURLs {
		if !strings.Contains(htmlStr, wantURL) {
			t.Errorf("index.html missing expected URL %q", wantURL)
		}
	}
	for _, requiredFragment := range []string{
		`property="og:title"`,
		`property="og:image"`,
		`https://golangkorea.github.io/social/assets/gopher.png`,
		`rel="noopener noreferrer"`,
		`src="assets/gopher.png"`,
	} {
		if !strings.Contains(htmlStr, requiredFragment) {
			t.Errorf("index.html missing required fragment %q", requiredFragment)
		}
	}

	// Verify HTML escaping for untrusted text fields.
	xssCfg := cfg
	xssCfg.Profile.Tagline = `<script>alert("xss")</script>`
	rendered, err := site.RenderIndex(xssCfg, 2026)
	if err != nil {
		t.Fatalf("RenderIndex error = %v", err)
	}
	if bytes.Contains(rendered, []byte(`<script>alert("xss")</script>`)) {
		t.Fatal("expected tagline script tag to be HTML-escaped")
	}
}

func TestHandler(t *testing.T) {
	cfgPath := filepath.Join("..", "..", "data", "site.json")
	cfg, err := site.LoadFile(cfgPath)
	if err != nil {
		t.Fatalf("LoadFile error = %v", err)
	}

	h, err := site.NewHandler(cfg)
	if err != nil {
		t.Fatalf("NewHandler error = %v", err)
	}

	t.Run("GET root", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET / status = %d, want 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "GDG Golang Korea") {
			t.Fatal("GET / response missing site title")
		}
	})

	t.Run("GET asset", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/assets/gopher.png", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /assets/gopher.png status = %d, want 200", rec.Code)
		}
		if !bytes.HasPrefix(rec.Body.Bytes(), []byte("\x89PNG")) {
			t.Fatal("GET /assets/gopher.png did not return PNG header")
		}
	})

	t.Run("GET missing returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/missing", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET /missing status = %d, want 404", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "404 NOT FOUND") {
			t.Fatal("GET /missing response missing 404 body")
		}
	})
}
