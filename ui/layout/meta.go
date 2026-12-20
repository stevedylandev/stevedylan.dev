package layout

import (
	"strings"

	"go.stevedylan.dev/internal/config"
)

// Meta is the per-page metadata passed to the base layout.
type Meta struct {
	Title       string
	Description string
	OGImage     string
	ArticleDate string
	AtUri       string
}

// FullTitle renders "<page> • <site title>".
func (m Meta) FullTitle() string {
	return m.Title + " • " + config.Site.Title
}

// Desc falls back to the site description when the page has none.
func (m Meta) Desc() string {
	if m.Description != "" {
		return m.Description
	}
	return config.Site.Description
}

// Canonical returns the absolute URL for a page path.
func (m Meta) Canonical(path string) string {
	return config.Site.SiteURL + path
}

// OGType is "article" for dated posts, "website" otherwise.
func (m Meta) OGType() string {
	if m.ArticleDate != "" {
		return "article"
	}
	return "website"
}

// SocialImage resolves the og/twitter image to an absolute URL,
// defaulting to /og.png.
func (m Meta) SocialImage() string {
	if m.OGImage == "" {
		return config.Site.SiteURL + "/og.png"
	}
	if strings.HasPrefix(m.OGImage, "http") {
		return m.OGImage
	}
	return config.Site.SiteURL + m.OGImage
}
