// Package content loads the embedded post/ and page/ markdown
// collections and renders them to HTML.
package content

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"go.stevedylan.dev/internal/render"
)

//go:embed all:post all:page
var contentFS embed.FS

// Embedded returns the content tree (post/ and page/) as an fs.FS rooted
// like os.DirFS("content").
func Embedded() fs.FS { return contentFS }

type Post struct {
	Slug        string
	Title       string
	Description string
	PublishDate time.Time
	Tags        []string // lowercased, deduped
	OGImage     string   // site-relative path or absolute URL; empty = default
	Hidden      bool     // renders at its URL but stays out of listings
	AtUri       string

	HTML     string
	Headings []render.Heading

	// Raw is the markdown body without frontmatter; kept for feed rendering.
	Raw []byte
}

// frontmatter mirrors the post schema. Dates arrive in two formats in the
// wild ("30 Jan 2026" and RFC3339 from later posts), so keep it a string
// and parse flexibly.
type frontmatter struct {
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	PublishDate string   `yaml:"publishDate"`
	Tags        []string `yaml:"tags"`
	OGImage     string   `yaml:"ogImage"`
	Hidden      *bool    `yaml:"hidden"`
	AtUri       string   `yaml:"atUri"`
}

var dateLayouts = []string{
	"2 Jan 2006", // early posts
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02",
}

func parseDate(s string) (time.Time, error) {
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognised date %q", s)
}

func splitFrontmatter(src []byte) ([]byte, []byte, error) {
	trimmed := strings.TrimLeft(string(src), "\n")
	if !strings.HasPrefix(trimmed, "---") {
		return nil, nil, fmt.Errorf("missing frontmatter")
	}
	rest := trimmed[3:]
	if !strings.HasPrefix(rest, "\n") {
		return nil, nil, fmt.Errorf("malformed frontmatter delimiter")
	}
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return nil, nil, fmt.Errorf("unterminated frontmatter")
	}
	fm := rest[:end]
	body := rest[end+4:]
	return []byte(fm), []byte(strings.TrimPrefix(body, "\n")), nil
}

func normalizeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		low := strings.ToLower(strings.TrimSpace(t))
		if low == "" {
			continue
		}
		if _, ok := seen[low]; ok {
			continue
		}
		seen[low] = struct{}{}
		out = append(out, low)
	}
	return out
}

func parsePost(name string, src []byte) (Post, error) {
	fmBytes, body, err := splitFrontmatter(src)
	if err != nil {
		return Post{}, fmt.Errorf("%s: %w", name, err)
	}
	var fm frontmatter
	if err := yaml.Unmarshal(fmBytes, &fm); err != nil {
		return Post{}, fmt.Errorf("%s: frontmatter: %w", name, err)
	}
	if fm.Title == "" || fm.Description == "" || fm.PublishDate == "" {
		return Post{}, fmt.Errorf("%s: title, description and publishDate are required", name)
	}
	date, err := parseDate(fm.PublishDate)
	if err != nil {
		return Post{}, fmt.Errorf("%s: publishDate: %w", name, err)
	}
	p := Post{
		Slug:        strings.TrimSuffix(path.Base(name), path.Ext(name)),
		Title:       fm.Title,
		Description: fm.Description,
		PublishDate: date,
		Tags:        normalizeTags(fm.Tags),
		OGImage:     fm.OGImage,
		AtUri:       fm.AtUri,
		Raw:         body,
	}
	if fm.Hidden != nil {
		p.Hidden = *fm.Hidden
	}
	return p, nil
}

type Store struct {
	Posts      []Post
	BySlug     map[string]*Post
	Pages      []Page
	PageBySlug map[string]*Page
}

type Page struct {
	Slug  string
	Title string // optional frontmatter title
	HTML  string
}

type pageFrontmatter struct {
	Title string `yaml:"title"`
}

func parsePage(name string, src []byte) (Page, error) {
	p := Page{
		Slug: strings.TrimSuffix(path.Base(name), path.Ext(name)),
	}
	// Frontmatter is optional in the page collection.
	fmBytes, _, err := splitFrontmatter(src)
	if err != nil {
		return p, nil
	}
	var fm pageFrontmatter
	if err := yaml.Unmarshal(fmBytes, &fm); err != nil {
		return Page{}, fmt.Errorf("%s: frontmatter: %w", name, err)
	}
	p.Title = fm.Title
	return p, nil
}

// Load reads post/*.md and page/*.md from fsys, renders each with r, and
// returns the store.
func Load(fsys fs.FS, r *render.Renderer) (*Store, error) {
	store := &Store{BySlug: make(map[string]*Post), PageBySlug: make(map[string]*Page)}

	entries, err := fs.ReadDir(fsys, "post")
	if err != nil {
		return nil, fmt.Errorf("read post dir: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || (path.Ext(e.Name()) != ".md" && path.Ext(e.Name()) != ".mdx") {
			continue
		}
		src, err := fs.ReadFile(fsys, path.Join("post", e.Name()))
		if err != nil {
			return nil, err
		}
		p, err := parsePost(e.Name(), src)
		if err != nil {
			return nil, err
		}
		html, headings, err := r.Markdown(p.Raw)
		if err != nil {
			return nil, fmt.Errorf("%s: render: %w", e.Name(), err)
		}
		p.HTML, p.Headings = html, headings
		store.Posts = append(store.Posts, p)
	}
	sort.SliceStable(store.Posts, func(i, j int) bool {
		return store.Posts[i].PublishDate.After(store.Posts[j].PublishDate)
	})
	for i := range store.Posts {
		store.BySlug[store.Posts[i].Slug] = &store.Posts[i]
	}

	// The page collection is optional (dev trees may not have it yet).
	if pageEntries, err := fs.ReadDir(fsys, "page"); err == nil {
		for _, e := range pageEntries {
			if e.IsDir() || (path.Ext(e.Name()) != ".md" && path.Ext(e.Name()) != ".mdx") {
				continue
			}
			src, err := fs.ReadFile(fsys, path.Join("page", e.Name()))
			if err != nil {
				return nil, err
			}
			p, err := parsePage(e.Name(), src)
			if err != nil {
				return nil, err
			}
			html, _, err := r.Markdown(bodyOf(src))
			if err != nil {
				return nil, fmt.Errorf("%s: render: %w", e.Name(), err)
			}
			p.HTML = html
			store.Pages = append(store.Pages, p)
		}
		for i := range store.Pages {
			store.PageBySlug[store.Pages[i].Slug] = &store.Pages[i]
		}
	}

	return store, nil
}

func bodyOf(src []byte) []byte {
	_, body, err := splitFrontmatter(src)
	if err != nil {
		return src
	}
	return body
}

// Visible returns non-hidden posts, date descending.
func (s *Store) Visible() []Post {
	out := make([]Post, 0, len(s.Posts))
	for _, p := range s.Posts {
		if !p.Hidden {
			out = append(out, p)
		}
	}
	return out
}

// Tags returns unique tags across ALL posts, hidden included.
func (s *Store) Tags() []string {
	seen := map[string]struct{}{}
	var out []string
	for _, p := range s.Posts {
		for _, t := range p.Tags {
			if _, ok := seen[t]; !ok {
				seen[t] = struct{}{}
				out = append(out, t)
			}
		}
	}
	return out
}

type TagCount struct {
	Tag   string
	Count int
}

// TagCounts counts tags across ALL posts, first-seen order.
func (s *Store) TagCounts() []TagCount {
	counts := map[string]int{}
	var order []string
	for _, p := range s.Posts {
		for _, t := range p.Tags {
			if _, ok := counts[t]; !ok {
				order = append(order, t)
			}
			counts[t]++
		}
	}
	out := make([]TagCount, 0, len(order))
	for _, t := range order {
		out = append(out, TagCount{Tag: t, Count: counts[t]})
	}
	return out
}

// VisibleByTag returns non-hidden posts with the tag, date descending.
func (s *Store) VisibleByTag(tag string) []Post {
	tag = strings.ToLower(tag)
	var out []Post
	for _, p := range s.Posts {
		if p.Hidden {
			continue
		}
		for _, t := range p.Tags {
			if t == tag {
				out = append(out, p)
				break
			}
		}
	}
	return out
}
