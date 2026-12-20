// Package feed generates the site's XML outputs: the RSS feeds
// (/rss.xml, /feed.xml) and the sitemap pair.
package feed

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/microcosm-cc/bluemonday"

	"go.stevedylan.dev/content"
	"go.stevedylan.dev/internal/clients"
	"go.stevedylan.dev/internal/config"
	"go.stevedylan.dev/internal/render"
)

var sanitizer = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowImages()
	p.AllowRelativeURLs(true)
	p.AllowElements("figure", "figcaption", "article", "section", "header", "footer", "main", "nav", "aside", "address", "hgroup", "dl", "dt", "dd", "wbr")
	return p
}()

// plain is the feed markdown pipeline (no highlighting/components).
var plain = render.NewPlain()

var imgSrcRe = regexp.MustCompile(`(?i)(<img\b[^>]*?\bsrc=")([^"]+)(")`)

// absolutizeImages rewrites root-relative image srcs to absolute URLs so
// images render in RSS readers.
func absolutizeImages(html string) string {
	return imgSrcRe.ReplaceAllStringFunc(html, func(m string) string {
		parts := imgSrcRe.FindStringSubmatch(m)
		src := parts[2]
		if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "//") {
			return m
		}
		if strings.HasPrefix(src, "/") {
			return parts[1] + config.Site.SiteURL + src + parts[3]
		}
		return m
	})
}

func postContent(p content.Post) string {
	var buf bytes.Buffer
	if err := plain.MarkdownTo(&buf, p.Raw); err != nil {
		return ""
	}
	html := sanitizer.Sanitize(buf.String())
	html = absolutizeImages(html)
	return html
}

// RSS renders the channel. Root-relative image srcs are rewritten to
// absolute URLs so images render in RSS readers.
func RSS(store *content.Store) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:atom="http://www.w3.org/2005/Atom" xmlns:dc="http://purl.org/dc/elements/1.1/">` + "\n")
	b.WriteString("  <channel>\n")
	writeXML(&b, "title", config.Site.Title)
	writeXML(&b, "description", config.Site.Description)
	writeXML(&b, "link", config.Site.SiteURL)
	for _, p := range store.Visible() {
		link := config.Site.SiteURL + "/posts/" + p.Slug
		b.WriteString("    <item>\n")
		writeXML(&b, "title", p.Title)
		writeXML(&b, "description", p.Description)
		writeXML(&b, "pubDate", p.PublishDate.Format(time.RFC1123Z))
		writeXML(&b, "link", link)
		fmt.Fprintf(&b, "      <guid isPermaLink=\"true\">%s</guid>\n", xmlEscape(link))
		fmt.Fprintf(&b, "      <content:encoded>%s</content:encoded>\n", xmlEscape(postContent(p)))
		b.WriteString("    </item>\n")
	}
	b.WriteString("  </channel>\n</rss>\n")
	return b.Bytes(), nil
}

func SitemapIndex() []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	fmt.Fprintf(&b, "  <sitemap><loc>%s/sitemap-0.xml</loc></sitemap>\n", config.Site.SiteURL)
	b.WriteString("</sitemapindex>\n")
	return b.Bytes()
}

func Sitemap0(paths []string) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range paths {
		if p == "/404" {
			continue
		}
		fmt.Fprintf(&b, "  <url><loc>%s%s</loc></url>\n", config.Site.SiteURL, p)
	}
	b.WriteString("</urlset>\n")
	return b.Bytes()
}

// NowRSS renders the /now micro-post feed.
func NowRSS(posts []clients.NowPost) ([]byte, error) {
	title := "Steve's Updates"
	description := "Small updates from my life that don't quite fit into a blog"

	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:atom="http://www.w3.org/2005/Atom" xmlns:dc="http://purl.org/dc/elements/1.1/">` + "\n")
	b.WriteString("  <channel>\n")
	writeXML(&b, "title", title)
	writeXML(&b, "description", description)
	writeXML(&b, "link", config.Site.SiteURL)

	for _, p := range posts {
		link := config.Site.SiteURL + "/now/" + p.Slug
		fallback := stripMarkdown(trimContent(p.Content, 70), p.Slug)
		itemTitle := fallback
		if p.Title != nil && *p.Title != "" {
			itemTitle = *p.Title
		}
		itemDesc := fallback
		if p.MetaDescription != nil && *p.MetaDescription != "" {
			itemDesc = *p.MetaDescription
		} else if p.Title != nil && *p.Title != "" {
			itemDesc = *p.Title
		}
		content := p.Content
		if content == "" && p.Title != nil {
			content = *p.Title
		}
		var htmlBuf bytes.Buffer
		if err := plain.MarkdownTo(&htmlBuf, []byte(content)); err != nil {
			continue
		}
		pubDate := time.Time{}
		if p.PublishedDate != nil {
			if t, err := time.Parse(time.RFC3339, *p.PublishedDate); err == nil {
				pubDate = t
			}
		}

		b.WriteString("    <item>\n")
		writeXML(&b, "title", itemTitle)
		writeXML(&b, "description", itemDesc)
		writeXML(&b, "pubDate", pubDate.Format(time.RFC1123Z))
		writeXML(&b, "link", link)
		fmt.Fprintf(&b, "      <guid isPermaLink=\"true\">%s</guid>\n", xmlEscape(link))
		fmt.Fprintf(&b, "      <content:encoded>%s</content:encoded>\n", xmlEscape(absolutizeImages(sanitizer.Sanitize(htmlBuf.String()))))
		b.WriteString("    </item>\n")
	}
	b.WriteString("  </channel>\n</rss>\n")
	return b.Bytes(), nil
}

func trimContent(content string, n int) string {
	if content == "" {
		return ""
	}
	runes := []rune(content)
	if len(runes) > n {
		return string(runes[:n]) + "..."
	}
	return content
}

// textOnly strips all tags (bluemonday with an empty policy).
var textOnly = func() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowRelativeURLs(true)
	return p
}()

func stripMarkdown(text, fallback string) string {
	if text == "" {
		return fallback
	}
	var htmlBuf bytes.Buffer
	if err := plain.MarkdownTo(&htmlBuf, []byte(text)); err != nil {
		return fallback
	}
	return strings.TrimSpace(textOnly.Sanitize(htmlBuf.String()))
}

func writeXML(b *bytes.Buffer, tag, value string) {
	fmt.Fprintf(b, "    <%s>%s</%s>\n", tag, xmlEscape(value), tag)
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
