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
	"https://www.youtube.com/@golangkorea8237",
	"https://golangkorea.github.io/social-posts/",
	"https://golangkorea.github.io/social-posts/news/",
	"https://golangkorea.github.io/effective-go/",
	"https://golangkorea.github.io/golang-spec/",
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
	if cfg.Announcement == nil {
		t.Fatal("expected Announcement to be configured in data/site.json")
	}
	if got, want := cfg.Announcement.URL, "https://forms.gle/jbKQ3msvkw945q1YA"; got != want {
		t.Errorf("Announcement.URL = %q, want %q", got, want)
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
		{
			name: "invalid announcement url",
			mutate: func(c *site.Config) {
				c.Announcement = &site.Announcement{
					Title:      "운영진 모집",
					ButtonText: "지원하기",
					URL:        "javascript:alert(1)",
				}
			},
		},
		{
			name: "empty announcement title",
			mutate: func(c *site.Config) {
				c.Announcement = &site.Announcement{
					Title:      " ",
					ButtonText: "지원하기",
					URL:        "https://forms.gle/jbKQ3msvkw945q1YA",
				}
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

func TestValidateCollectsMultipleErrors(t *testing.T) {
	cfg := site.Config{
		BaseURL: "not-a-url",
		Profile: site.Profile{Name: ""},
		Sections: []site.Section{
			{
				ID:     "bad",
				Title:  "",
				Accent: "purple",
				Links: []site.Link{
					{Title: "", URL: "javascript:alert(1)", Icon: "myspace"},
				},
			},
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected combined validation error, got nil")
	}
	msg := err.Error()
	for _, want := range []string{
		"profile.name is required",
		"base_url is invalid",
		"sections[0].title is required",
		`sections[0].accent "purple" is invalid`,
		"sections[0].links[0].title is required",
		`sections[0].links[0].icon "myspace" is unknown`,
		"sections[0].links[0].url must be an http or https URL with a host",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("combined error missing %q; got:\n%s", want, msg)
		}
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

	for _, rel := range []string{"index.html", "404.html", "robots.txt", ".nojekyll", filepath.Join("assets", "logo.jpg")} {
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
		`https://golangkorea.github.io/social/assets/logo.jpg`,
		`rel="noopener noreferrer"`,
		`src="assets/logo.jpg"`,
		`name="color-scheme"`,
		`id="meta-theme-color"`,
		`prefers-color-scheme: dark`,
		`id="theme-toggle-btn"`,
		`data-theme`,
		`https://forms.gle/jbKQ3msvkw945q1YA`,
		`GDG Golang Korea 운영진 상시모집`,
		`class="ticker-bar"`,
		`class="recruit-cta"`,
		`class="icon-badge icon-youtube"`,
		`class="icon-badge icon-archive"`,
		`class="icon-badge icon-news"`,
		`class="icon-badge icon-book"`,
		`class="icon-badge icon-spec"`,
		`아카이브 &amp; 한국어 문서`,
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
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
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
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/assets/logo.jpg", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /assets/logo.jpg status = %d, want 200", rec.Code)
		}
		if !bytes.HasPrefix(rec.Body.Bytes(), []byte("\xff\xd8\xff")) {
			t.Fatal("GET /assets/logo.jpg did not return JPEG header")
		}
	})

	t.Run("GET missing returns 404", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/missing", nil)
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
