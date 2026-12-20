// Package server wires the router: static routes from the route table,
// the chroma stylesheet, static assets, SSR handlers, and (in dev mode)
// content hot reload plus the SSE live-reload endpoint.
package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"go.stevedylan.dev/content"
	"go.stevedylan.dev/internal/clients"
	"go.stevedylan.dev/internal/config"
	"go.stevedylan.dev/internal/feed"
	"go.stevedylan.dev/internal/render"
	"go.stevedylan.dev/internal/routes"
	"go.stevedylan.dev/internal/site"
	"go.stevedylan.dev/internal/webmention"
	"go.stevedylan.dev/ui/pages"
)

type Options struct {
	// Dev enables request logging, content hot reload, the live-reload
	// endpoint, and the reload script in rendered pages.
	Dev bool
	// Static is the static asset tree, rooted at its content (e.g.
	// "css/site.css", "favicon.ico"). Embedded in production,
	// os.DirFS("assets/static") in dev so asset changes appear live.
	Static fs.FS
	// Content is the content tree (posts under "post/"). Embedded in
	// production; on-disk in dev.
	Content fs.FS
	// Services are the backing service base URLs.
	Services config.Services
	// Webmentions is the SQLite-backed webmention store + endpoint handler.
	Webmentions *webmention.Handler
}

// Server is the site's HTTP handler.
type Server struct {
	opts        Options
	hub         *hub
	md          *render.Renderer
	clients     *clients.Clients
	webmentions *webmention.Handler
	mu          sync.Mutex
	store       *content.Store
	router      http.Handler // prod router, built once
}

// New builds the router, loading content once. In dev mode the store and
// router are rebuilt from disk on every request (see ServeHTTP).
func New(opts Options) (*Server, error) {
	s := &Server{
		opts:        opts,
		hub:         newHub(),
		md:          site.NewRenderer(),
		clients:     clients.New(opts.Services),
		webmentions: opts.Webmentions,
	}
	store, err := content.Load(opts.Content, s.md)
	if err != nil {
		return nil, err
	}
	s.store = store
	s.router = s.buildRouter(store)
	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.opts.Dev {
		s.mu.Lock()
		if store, err := content.Load(s.opts.Content, s.md); err == nil {
			s.store = store
			s.router = s.buildRouter(store)
		}
		router := s.router
		s.mu.Unlock()
		router.ServeHTTP(w, r)
		return
	}
	s.mu.Lock()
	router := s.router
	s.mu.Unlock()
	router.ServeHTTP(w, r)
}

func (s *Server) buildRouter(store *content.Store) chi.Router {
	r := chi.NewRouter()

	if s.opts.Dev {
		r.Use(middleware.Logger)
	}

	r.Get("/css/chroma.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		if err := render.WriteChromaCSS(w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	r.Get("/rss.xml", func(w http.ResponseWriter, r *http.Request) {
		writeXMLFile(w, store, func(s *content.Store) ([]byte, error) { return feed.RSS(s) })
	})
	r.Get("/feed.xml", func(w http.ResponseWriter, r *http.Request) {
		writeXMLFile(w, store, func(s *content.Store) ([]byte, error) { return feed.RSS(s) })
	})
	r.Get("/sitemap-index.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		_, _ = w.Write(feed.SitemapIndex())
	})
	r.Get("/sitemap-0.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		var paths []string
		for _, p := range routes.All(store) {
			paths = append(paths, p.Path)
		}
		_, _ = w.Write(feed.Sitemap0(paths))
	})

	for _, p := range routes.All(store) {
		if p.Path == "/404" {
			continue // wired as the fallback below
		}
		r.Get(p.Path, pageHandler(p, s.opts.Dev))
	}

	// Static assets, falling back to the 404 page for unknown paths.
	static := &staticHandler{fsys: s.opts.Static, dev: s.opts.Dev}
	r.Handle("/*", static)
	r.NotFound(static.ServeHTTP)

	if s.opts.Dev {
		r.Get("/__dev/events", s.hub.serve)
	}

	s.registerSSR(r)

	return r
}

func pageHandler(p routes.Page, dev bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = p.Render(dev).Render(r.Context(), w)
	}
}

func writeXMLFile(w http.ResponseWriter, store *content.Store, gen func(*content.Store) ([]byte, error)) {
	body, err := gen(store)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write(body)
}

// staticHandler serves files from the static tree with cache headers,
// rendering the 404 page for anything that isn't a real file (no
// directory listings).
type staticHandler struct {
	fsys fs.FS
	dev  bool
}

func (s *staticHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" || name == "." {
		s.notFound(w, r)
		return
	}
	st, err := fs.Stat(s.fsys, name)
	if err != nil || st.IsDir() {
		s.notFound(w, r)
		return
	}
	if s.dev {
		// Always revalidate in dev so ?v= can't pin a stale stylesheet
		// while tailwind --watch rebuilds it.
		w.Header().Set("Cache-Control", "no-cache")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	http.FileServerFS(s.fsys).ServeHTTP(w, r)
}

func (s *staticHandler) notFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	_ = pages.NotFound(s.dev).Render(r.Context(), w)
}
