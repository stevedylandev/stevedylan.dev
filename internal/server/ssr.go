package server

// ssr.go registers the per-request dynamic routes. Each handler fetches
// from its backing service and renders with graceful degradation when
// the upstream fails.

import (
	"errors"
	"net/http"
	"sort"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"

	"go.stevedylan.dev/internal/clients"
	"go.stevedylan.dev/internal/feed"
	"go.stevedylan.dev/internal/webmention"
	"go.stevedylan.dev/ui/pages"
)

func (s *Server) registerSSR(r chi.Router) {
	dev := s.opts.Dev

	r.Get("/git", func(w http.ResponseWriter, req *http.Request) {
		repos, err := s.clients.Repos(req.Context())
		renderPage(w, req, pages.GitPage(repos, errString(err), dev))
	})

	r.Get("/library", func(w http.ResponseWriter, req *http.Request) {
		books, err := s.clients.Books(req.Context())
		renderPage(w, req, pages.LibraryPage(books, errString(err), dev))
	})

	r.Get("/bookmarks", func(w http.ResponseWriter, req *http.Request) {
		cats, err := s.clients.BookmarkCategories(req.Context())
		renderPage(w, req, pages.BookmarksPage(cats, errString(err), dev))
	})

	r.Get("/blogroll", func(w http.ResponseWriter, req *http.Request) {
		feeds, err := s.clients.Subscriptions(req.Context())
		renderPage(w, req, pages.BlogrollPage(feeds, errString(err), dev))
	})

	r.Get("/quotes", func(w http.ResponseWriter, req *http.Request) {
		quote, err := s.clients.QuoteToday(req.Context())
		renderPage(w, req, pages.QuotesPage(quote, errString(err), dev))
	})

	r.Get("/webmentions", func(w http.ResponseWriter, req *http.Request) {
		var groups []pages.MentionGroup
		if mentions, err := s.opts.Webmentions.Store.List(""); err == nil {
			groups = groupMentions(mentions)
		}
		renderPage(w, req, pages.WebmentionsPage(groups, dev))
	})

	r.Get("/now", func(w http.ResponseWriter, req *http.Request) {
		weather, _ := s.clients.Weather(req.Context())
		posts, err := s.clients.NowPosts(req.Context())
		renderPage(w, req, pages.NowPage(weather, posts, err != nil, dev))
	})

	// Registered before /now/{slug} so the literal route wins.
	r.Get("/now/rss.xml", func(w http.ResponseWriter, req *http.Request) {
		posts, err := s.clients.NowPosts(req.Context())
		if err != nil {
			posts = nil
		}
		body, err2 := feed.NowRSS(posts)
		if err2 != nil {
			http.Error(w, err2.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		_, _ = w.Write(body)
	})

	r.Get("/now/{slug}", func(w http.ResponseWriter, req *http.Request) {
		slug := chi.URLParam(req, "slug")
		post, err := s.clients.NowPost(req.Context(), slug)
		if errors.Is(err, clients.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			renderPage(w, req, pages.NowPostPage(nil, http.StatusNotFound, "", dev))
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			renderPage(w, req, pages.NowPostPage(nil, http.StatusInternalServerError, errString(err), dev))
			return
		}
		renderPage(w, req, pages.NowPostPage(post, http.StatusOK, "", dev))
	})

	r.Get("/cellar", func(w http.ResponseWriter, req *http.Request) {
		wines, err := s.clients.Wines(req.Context())
		renderPage(w, req, pages.CellarPage(wines, s.opts.Services.CellarPublic, errString(err), dev))
	})

	r.Get("/cellar/{shortID}", func(w http.ResponseWriter, req *http.Request) {
		shortID := chi.URLParam(req, "shortID")
		wine, err := s.clients.Wine(req.Context(), shortID)
		if errors.Is(err, clients.ErrNotFound) {
			http.Redirect(w, req, "/404", http.StatusFound)
			return
		}
		renderPage(w, req, pages.WineDetailPage(wine, s.opts.Services.CellarPublic, errString(err), dev))
	})

	r.Get("/art-calendar", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600, s-maxage=86400")
		artwork, err := s.clients.ArtworkToday(req.Context())
		renderPage(w, req, pages.ArtCalendarPage(artwork, errString(err), dev))
	})

	r.Post("/api/webmention", s.webmentions.Accept)
	r.Get("/api/webmention", s.webmentions.ListJSON)
}

func renderPage(w http.ResponseWriter, req *http.Request, c templ.Component) {
	_ = c.Render(req.Context(), w)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// groupMentions groups mentions by target, newest first within a group,
// most-mentioned groups first.
func groupMentions(mentions []webmention.Mention) []pages.MentionGroup {
	byTarget := make(map[string][]pages.Mention)
	var order []string
	for _, m := range mentions {
		if _, ok := byTarget[m.Target]; !ok {
			order = append(order, m.Target)
		}
		byTarget[m.Target] = append(byTarget[m.Target], pages.Mention{
			Source:     m.Source,
			Target:     m.Target,
			VerifiedAt: m.VerifiedAt,
		})
	}
	groups := make([]pages.MentionGroup, 0, len(order))
	for _, target := range order {
		items := byTarget[target]
		sort.SliceStable(items, func(i, j int) bool {
			return items[i].VerifiedAt > items[j].VerifiedAt
		})
		groups = append(groups, pages.MentionGroup{Target: target, Items: items})
	}
	sort.SliceStable(groups, func(i, j int) bool {
		return len(groups[i].Items) > len(groups[j].Items)
	})
	return groups
}
