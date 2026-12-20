// Package config holds site-wide metadata and the base URLs of the
// self-hosted services that back the SSR pages.
package config

import "os"

type SiteMeta struct {
	Author      string
	Title       string
	Description string
	Lang        string
	OGLocale    string
	SiteURL     string
}

var Site = SiteMeta{
	Author:      "Steve Simkins",
	Title:       "Steve Simkins",
	Description: "DX Engineer | Defending the Open Web",
	Lang:        "en-GB",
	OGLocale:    "en_GB",
	SiteURL:     "https://stevedylan.dev",
}

// Services holds the base URLs of the self-hosted APIs that back the SSR
// pages. Defaults are the public URLs; on the server they are overridden
// with loopback URLs (deploy/site.env) so SSR fetches never leave the
// machine.
type Services struct {
	Git       string
	Library   string
	Bookmarks string
	Feeds     string
	Quotes    string
	Posts     string
	Cellar    string
	Easel     string

	// CellarPublic is the browser-facing cellar base for <img> sources
	// (bottle photos, taste charts) — always the public URL.
	CellarPublic string
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func LoadServices() Services {
	return Services{
		Git:          envOr("SITE_GIT_URL", "https://git.stevedylan.dev"),
		Library:      envOr("SITE_LIBRARY_URL", "https://library.stevedylan.dev"),
		Bookmarks:    envOr("SITE_BOOKMARKS_URL", "https://bookmarks.stevedylan.dev"),
		Feeds:        envOr("SITE_FEEDS_URL", "https://feeds.stevedylan.dev"),
		Quotes:       envOr("SITE_QUOTES_URL", "https://quotes.stevedylan.dev"),
		Posts:        envOr("SITE_POSTS_URL", "https://posts.stevedylan.dev"),
		Cellar:       envOr("SITE_CELLAR_URL", "https://cellar.stevedylan.dev"),
		Easel:        envOr("SITE_EASEL_URL", "https://easel.stevedylan.dev"),
		CellarPublic: envOr("SITE_CELLAR_PUBLIC_URL", "https://cellar.stevedylan.dev"),
	}
}

func Addr() string {
	return envOr("SITE_ADDR", ":8080")
}

func WebMentionsDB() string {
	return envOr("SITE_WEBMENTIONS_DB", "webmentions.db")
}

// AllowedHost is the host webmention targets must be on; set to e.g.
// "localhost:8080" in local testing.
func AllowedHost() string {
	return envOr("SITE_ALLOWED_HOST", "stevedylan.dev")
}
