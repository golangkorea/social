package site

import (
	json "encoding/json/v2"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
)

var allowedAccents = []string{"", "cyan", "yellow", "pink", "green"}

// Config holds the complete site configuration loaded from JSON.
type Config struct {
	BaseURL      string        `json:"base_url"`
	RepoURL      string        `json:"repo_url"`
	Profile      Profile       `json:"profile"`
	Announcement *Announcement `json:"announcement,omitzero"`
	Sections     []Section     `json:"sections"`
}

// Announcement configures an optional top marquee ticker and spotlight CTA button.
type Announcement struct {
	Badge      string   `json:"badge"`
	Title      string   `json:"title"`
	Subtitle   string   `json:"subtitle"`
	ButtonText string   `json:"button_text"`
	URL        string   `json:"url"`
	Ticker     []string `json:"ticker"`
}

// Profile describes the community identity shown in the hero section.
type Profile struct {
	Name       string `json:"name"`
	Handle     string `json:"handle"`
	Tagline    string `json:"tagline"`
	Badge      string `json:"badge"`
	AvatarPath string `json:"avatar_path"`
	AvatarAlt  string `json:"avatar_alt"`
}

// Section groups related social links under a visual header.
type Section struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Label  string `json:"label"`
	Accent string `json:"accent"`
	Links  []Link `json:"links"`
}

// Link represents a single destination card in the Linktree page.
type Link struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Handle   string `json:"handle"`
	URL      string `json:"url"`
	Icon     string `json:"icon"`
}

// Parse decodes raw JSON bytes into Config and validates every field.
func Parse(data []byte) (Config, error) {
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse site config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// LoadFile reads and validates a site configuration JSON file.
func LoadFile(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read site config %s: %w", path, err)
	}
	return Parse(data)
}

// Validate checks that required fields, URLs, accents, and icon identifiers are valid.
func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.Profile.Name) == "" {
		errs = append(errs, errors.New("profile.name is required"))
	}
	if err := validateHTTPURL("base_url", c.BaseURL); err != nil {
		errs = append(errs, err)
	}
	if strings.TrimSpace(c.RepoURL) != "" {
		if err := validateHTTPURL("repo_url", c.RepoURL); err != nil {
			errs = append(errs, err)
		}
	}
	if c.Announcement != nil {
		if strings.TrimSpace(c.Announcement.Title) == "" {
			errs = append(errs, errors.New("announcement.title is required"))
		}
		if strings.TrimSpace(c.Announcement.ButtonText) == "" {
			errs = append(errs, errors.New("announcement.button_text is required"))
		}
		if err := validateHTTPURL("announcement.url", c.Announcement.URL); err != nil {
			errs = append(errs, err)
		}
	}
	if len(c.Sections) == 0 {
		errs = append(errs, errors.New("at least one section is required"))
	} else {
		linkCount := 0
		for si, sec := range c.Sections {
			if strings.TrimSpace(sec.Title) == "" {
				errs = append(errs, fmt.Errorf("sections[%d].title is required", si))
			}
			if !slices.Contains(allowedAccents, sec.Accent) {
				errs = append(errs, fmt.Errorf("sections[%d].accent %q is invalid", si, sec.Accent))
			}
			for li, link := range sec.Links {
				if strings.TrimSpace(link.Title) == "" {
					errs = append(errs, fmt.Errorf("sections[%d].links[%d].title is required", si, li))
				}
				if !HasIcon(link.Icon) {
					errs = append(errs, fmt.Errorf("sections[%d].links[%d].icon %q is unknown", si, li, link.Icon))
				}
				field := fmt.Sprintf("sections[%d].links[%d].url", si, li)
				if err := validateHTTPURL(field, link.URL); err != nil {
					errs = append(errs, err)
				}
				linkCount++
			}
		}
		if linkCount == 0 {
			errs = append(errs, errors.New("at least one link is required"))
		}
	}
	return errors.Join(errs...)
}

// AllLinks returns a flat slice of all links across all sections in display order.
func (c Config) AllLinks() []Link {
	total := 0
	for _, sec := range c.Sections {
		total += len(sec.Links)
	}
	out := make([]Link, 0, total)
	for _, sec := range c.Sections {
		out = append(out, sec.Links...)
	}
	return out
}

// OGImageURL joins BaseURL and Profile.AvatarPath for Open Graph metadata.
func (c Config) OGImageURL() string {
	avatar := strings.TrimLeft(c.Profile.AvatarPath, "/")
	if avatar == "" {
		return ""
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		return avatar
	}
	return base + "/" + avatar
}

func validateHTTPURL(field, raw string) error {
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("%s is required", field)
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("%s is invalid: %w", field, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("%s must be an http or https URL with a host", field)
	}
	return nil
}
