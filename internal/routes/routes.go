// Package routes holds the static route table: every prerendered page
// and the function that renders it. Shared by -mode build (renders to
// dist/) and -mode serve (renders per request).
package routes

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/a-h/templ"

	"go.stevedylan.dev/content"
	"go.stevedylan.dev/internal/feed"
	"go.stevedylan.dev/internal/render"
	"go.stevedylan.dev/ui/pages"
)

const PageSize = 10

// Page is one static route.
type Page struct {
	Path   string
	Render func(dev bool) templ.Component
}

// Pages holds the hand-written routes (404 is special-cased by the
// server and build; the home page and markdown pages are content-derived
// via All).
var Pages = []Page{
	{Path: "/404", Render: func(dev bool) templ.Component { return pages.NotFound(dev) }},
	{Path: "/cv", Render: func(dev bool) templ.Component { return pages.CV(dev) }},
	{Path: "/birds", Render: func(dev bool) templ.Component { return pages.Birds(dev) }},
	{Path: "/projects", Render: func(dev bool) templ.Component { return pages.Projects(dev) }},
	{Path: "/links", Render: func(dev bool) templ.Component { return pages.Links(dev) }},
	{Path: "/feeds", Render: func(dev bool) templ.Component { return pages.Feeds(dev) }},
	{Path: "/videos", Render: func(dev bool) templ.Component { return pages.Videos(dev) }},
	{Path: "/soundboard", Render: func(dev bool) templ.Component { return pages.Soundboard(dev) }},
	{Path: "/murmurations", Render: func(dev bool) templ.Component { return pages.Murmurations(dev) }},
}

// markdownRoutes maps page-collection slugs to their routes and meta.
var markdownRoutes = map[string]struct{ Path, Title, Description string }{
	"about": {Path: "/about", Title: "/about", Description: "More about Steve Simkins"},
	"ai":    {Path: "/ai", Title: "/ai", Description: "My personal philosophy and use of AI"},
	"lawn":  {Path: "/kill-your-lawn", Title: "/kill-your-lawn", Description: "Before it kills you"},
	"uses":  {Path: "/uses", Title: "/uses", Description: "Things I use every day"},
}

// All returns the full route table, including content-derived routes.
func All(store *content.Store) []Page {
	visible := store.Visible()

	out := make([]Page, 0, len(Pages)+len(store.Posts)*2)
	out = append(out, Pages...)

	// Home: 10 most recent visible posts.
	top := visible
	if len(top) > 10 {
		top = top[:10]
	}
	out = append(out, Page{
		Path:   "/",
		Render: func(dev bool) templ.Component { return pages.Home(top, dev) },
	})

	// Markdown pages from the page collection.
	for _, p := range store.Pages {
		route, ok := markdownRoutes[p.Slug]
		if !ok {
			continue
		}
		p := p
		out = append(out, Page{
			Path: route.Path,
			Render: func(dev bool) templ.Component {
				return pages.MarkdownPage(route.Path, route.Title, route.Description, p.HTML, dev)
			},
		})
	}

	// Blog index pages: /posts, /posts/2, …
	if n := pageCount(len(visible)); n > 0 {
		for i := 0; i < n; i++ {
			lo, hi := i*PageSize, min((i+1)*PageSize, len(visible))
			path, prev, next := paginateURL("/posts", i, n)
			posts := visible[lo:hi]
			out = append(out, Page{
				Path: path,
				Render: func(dev bool) templ.Component {
					return pages.BlogList(path, posts, prev, next, store.Tags(), dev)
				},
			})
		}
	}

	// Post pages — all posts, hidden included (they render at their URL,
	// just not in listings).
	for _, p := range store.Posts {
		out = append(out, Page{
			Path:   "/posts/" + p.Slug,
			Render: func(dev bool) templ.Component { return pages.Post(p, dev) },
		})
	}

	out = append(out, Page{
		Path:   "/tags",
		Render: func(dev bool) templ.Component { return pages.Tags(store.TagCounts(), dev) },
	})

	// Tag pages: /tags/{tag}, /tags/{tag}/2, …
	for _, tag := range store.Tags() {
		tagPosts := store.VisibleByTag(tag)
		for i := 0; i < pageCount(len(tagPosts)); i++ {
			lo, hi := i*PageSize, min((i+1)*PageSize, len(tagPosts))
			path, prev, next := paginateURL("/tags/"+tag, i, pageCount(len(tagPosts)))
			posts := tagPosts[lo:hi]
			out = append(out, Page{
				Path: path,
				Render: func(dev bool) templ.Component {
					return pages.TagPosts(path, tag, posts, prev, next, dev)
				},
			})
		}
	}

	return out
}

func pageCount(n int) int {
	if n == 0 {
		return 1 // always emit at least the first page
	}
	return (n + PageSize - 1) / PageSize
}

// paginateURL returns the path, prev URL and next URL for page idx
// (0-based) of a paginated route with n total pages. Empty strings mean
// "absent".
func paginateURL(base string, idx, n int) (path, prev, next string) {
	if idx > 0 {
		path = fmt.Sprintf("%s/%d", base, idx+1)
	} else {
		path = base
	}
	if idx-1 >= 0 {
		prev = pageURL(base, idx-1)
	}
	if idx+1 < n {
		next = pageURL(base, idx+1)
	}
	return path, prev, next
}

// pageURL returns the URL of relative page idx (0-based) under base, or
// "" when idx < 0. Page 0 is the bare base.
func pageURL(base string, idx int) string {
	if idx < 0 {
		return ""
	}
	if idx == 0 {
		return base
	}
	return fmt.Sprintf("%s/%d", base, idx+1)
}

func outputFile(routePath, outDir string) string {
	switch routePath {
	case "/":
		return filepath.Join(outDir, "index.html")
	case "/404":
		return filepath.Join(outDir, "404.html")
	default:
		return filepath.Join(outDir, strings.Trim(routePath, "/"), "index.html")
	}
}

// Build renders every static page into outDir, writes the chroma
// stylesheet, and copies the static asset tree alongside, producing a
// deployable directory. It returns the number of pages rendered.
func Build(outDir string, static fs.FS, store *content.Store) (int, error) {
	if err := os.MkdirAll(filepath.Join(outDir, "css"), 0o755); err != nil {
		return 0, err
	}
	cssFile, err := os.Create(filepath.Join(outDir, "css", "chroma.css"))
	if err != nil {
		return 0, err
	}
	err = render.WriteChromaCSS(cssFile)
	cssFile.Close()
	if err != nil {
		return 0, err
	}

	rendered := 0
	var paths []string
	for _, p := range All(store) {
		paths = append(paths, p.Path)
		target := outputFile(p.Path, outDir)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return rendered, err
		}
		f, err := os.Create(target)
		if err != nil {
			return rendered, err
		}
		err = p.Render(false).Render(context.Background(), f)
		f.Close()
		rendered++
		if err != nil {
			return rendered, fmt.Errorf("render %s: %w", p.Path, err)
		}
	}

	if err := writeFeedFiles(outDir, store, paths); err != nil {
		return rendered, err
	}
	return rendered, copyFS(static, ".", outDir)
}

func writeFeedFiles(outDir string, store *content.Store, paths []string) error {
	files := map[string][]byte{}
	rss, err := feed.RSS(store)
	if err != nil {
		return err
	}
	files["rss.xml"] = rss
	files["feed.xml"] = rss
	files["sitemap-index.xml"] = feed.SitemapIndex()
	files["sitemap-0.xml"] = feed.Sitemap0(paths)
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(outDir, name), body, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func copyFS(fsys fs.FS, dir, destRoot string) error {
	return fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(p, dir+"/")
		dest := filepath.Join(destRoot, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		src, err := fsys.Open(p)
		if err != nil {
			return err
		}
		defer src.Close()
		out, err := os.Create(dest)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = out.ReadFrom(src)
		return err
	})
}
