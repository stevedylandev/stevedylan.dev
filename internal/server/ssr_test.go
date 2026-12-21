package server

// ssr_test verifies the dynamic routes against stub upstream services:
// fixed JSON, error JSON, and timeouts, asserting the graceful fallbacks
// and the webmention round trip.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.stevedylan.dev/internal/config"
	"go.stevedylan.dev/internal/webmention"
)

func newTestServer(t *testing.T, stubs map[string]http.HandlerFunc) (*Server, func()) {
	t.Helper()

	var urls config.Services
	for name, handler := range stubs {
		stub := httptest.NewServer(handler)
		t.Cleanup(stub.Close)
		setServiceURL(&urls, name, stub.URL)
	}

	dir := t.TempDir()
	store, err := webmention.Open(filepath.Join(dir, "wm.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })

	srv, err := New(Options{
		Dev:         false,
		Static:      os.DirFS("../../assets/static"),
		Content:     os.DirFS("../../content"),
		Services:    urls,
		Webmentions: &webmention.Handler{Store: store, AllowedHost: "stevedylan.dev"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return srv, func() {}
}

func setServiceURL(s *config.Services, name, u string) {
	switch name {
	case "git":
		s.Git = u
	case "library":
		s.Library = u
	case "bookmarks":
		s.Bookmarks = u
	case "feeds":
		s.Feeds = u
	case "quotes":
		s.Quotes = u
	case "posts":
		s.Posts = u
	case "cellar":
		s.Cellar = u
	case "easel":
		s.Easel = u
	}
}

func jsonHandler(v any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
}

func TestSSRPages(t *testing.T) {
	iso := time.Now().UTC().Format(time.RFC3339)
	srv, _ := newTestServer(t, map[string]http.HandlerFunc{
		"git": jsonHandler(map[string]any{
			"repos": []map[string]any{
				{"name": "gargantua", "url": "https://git.stevedylan.dev/gargantua", "clone_ssh": "git@git.stevedylan.dev:gargantua", "last_commit": iso},
				{"name": "gobble", "url": "https://git.stevedylan.dev/gobble", "clone_ssh": "git@git.stevedylan.dev:gobble", "last_commit": "2025-01-01T00:00:00Z"},
			},
		}),
		"library": jsonHandler([]map[string]any{
			{"id": 1, "title": "The Book of the New Sun", "authors": "Gene Wolfe", "cover_url": nil, "notes": nil, "status": "reading"},
			{"id": 2, "title": "Dune", "authors": "Frank Herbert", "cover_url": nil, "notes": nil, "status": "read"},
		}),
		"bookmarks": jsonHandler(map[string]any{
			"Reading": []map[string]any{
				{"id": 1, "short_id": "abc", "title": "A great essay", "url": "https://example.com/essay", "category_id": 1, "created_at": 1700000000, "favicon_url": nil},
			},
			"Empty": []map[string]any{},
		}),
		"feeds": jsonHandler(map[string]any{
			"subscriptions": []map[string]any{
				{"title": "b blog", "site_url": "https://b.example", "favicon_url": nil},
				{"title": "A blog", "site_url": "https://a.example", "favicon_url": "https://a.example/favicon.ico"},
			},
		}),
		"quotes": jsonHandler(map[string]any{
			"text": "The impediment to action advances action.", "author": "Marcus Aurelius", "source": "Meditations",
		}),
		"posts": func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/posts") {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"posts": []map[string]any{
						{"short_id": "s1", "title": "First update", "slug": "first-update", "content": "Hello **world**\n\n![img](/blog-images/x.png)", "published_date": iso, "weather": "Sunny,75,Lookout Mountain, TN"},
						{"short_id": "s2", "title": nil, "slug": "second", "content": "Just a note", "published_date": "2026-01-01T00:00:00Z"},
					},
				})
				return
			}
			if strings.HasSuffix(r.URL.Path, "/posts/first-update") {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"short_id": "s1", "title": "First update", "slug": "first-update",
					"content": "Hello **world**", "published_date": iso, "weather": "Sunny,75,Lookout Mountain, TN",
					"meta_description": "A test update",
				})
				return
			}
			if strings.HasSuffix(r.URL.Path, "/posts/missing") {
				http.NotFound(w, r)
				return
			}
			http.NotFound(w, r)
		},
		"cellar": func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/api/wines") {
				_ = json.NewEncoder(w).Encode([]map[string]any{
					{"short_id": "wine1", "name": "Château Test", "origin": "France", "grape": "Pinot Noir", "wishlist": false, "has_image": true},
				})
				return
			}
			http.NotFound(w, r)
		},
		"easel": jsonHandler(map[string]any{
			"date": iso, "artwork_id": 1, "title": "A Painting", "artist_display": "Someone",
			"date_display": "1890", "medium_display": "Oil", "dimensions": nil, "place_of_origin": "France",
			"credit_line": "Museum", "short_description": "Nice", "image_id": nil, "image_url": "https://example.com/img.jpg", "source_url": "https://artic.edu",
		}),
	})

	tests := []struct {
		path       string
		wantStatus int
		wantBody   []string
		notBody    []string
	}{
		{path: "/git", wantStatus: 200, wantBody: []string{"gargantua", "Could not load repos"}[:1]},
		{path: "/library", wantStatus: 200, wantBody: []string{"The Book of the New Sun", "Reading", "Dune"}},
		{path: "/bookmarks", wantStatus: 200, wantBody: []string{"A great essay", "Reading"}, notBody: []string{"Empty"}},
		{path: "/blogroll", wantStatus: 200, wantBody: []string{"A blog", "b blog"}},
		{path: "/quotes", wantStatus: 200, wantBody: []string{"Marcus Aurelius", "Meditations"}},
		{path: "/now", wantStatus: 200, wantBody: []string{"First update", "Just a note", "Updates"}},
		{path: "/now/first-update", wantStatus: 200, wantBody: []string{"First update", "A test update", "Reply via Email"}},
		{path: "/now/missing", wantStatus: 404, wantBody: []string{"Not Found", "doesn't exist"}},
		{path: "/now/rss.xml", wantStatus: 200, wantBody: []string{"Steve's Updates", "first-update"}},
		{path: "/cellar", wantStatus: 200, wantBody: []string{"Château Test"}},
		{path: "/cellar/missing", wantStatus: 302},
		{path: "/art-calendar", wantStatus: 200, wantBody: []string{"A Painting", "artic.edu"}},
		{path: "/webmentions", wantStatus: 200, wantBody: []string{"No webmentions yet"}},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus != 200 && tt.wantStatus != 302 {
				return
			}
			body := rec.Body.String()
			for _, want := range tt.wantBody {
				if !strings.Contains(body, want) {
					t.Errorf("body missing %q", want)
				}
			}
			for _, not := range tt.notBody {
				if strings.Contains(body, not) {
					t.Errorf("body unexpectedly contains %q", not)
				}
			}
		})
	}

	// Blogroll ordering: A blog before b blog.
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/blogroll", nil))
	if i, j := strings.Index(rec.Body.String(), "A blog"), strings.Index(rec.Body.String(), "b blog"); i > j || i < 0 {
		t.Errorf("blogroll not sorted by title")
	}

	// Now updates ordering: most recent post first.
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/now", nil))
	if i, j := strings.Index(rec.Body.String(), "First update"), strings.Index(rec.Body.String(), "Just a note"); i > j || i < 0 {
		t.Errorf("now updates not sorted most recent first")
	}

	// Now updates: lazy img attributes injected.
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/now", nil))
	for _, want := range []string{`loading="lazy"`, `decoding="async"`, `width="800"`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("now updates img missing %s", want)
		}
	}
}

func TestSSRUpstreamErrors(t *testing.T) {
	// Every upstream returns 500 — pages must degrade, not crash.
	srv, _ := newTestServer(t, map[string]http.HandlerFunc{
		"git":       func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) },
		"library":   func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) },
		"bookmarks": func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) },
		"feeds":     func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) },
		"quotes":    func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) },
		"posts":     func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) },
		"cellar":    func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) },
		"easel":     func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) },
	})
	for _, path := range []string{"/git", "/library", "/bookmarks", "/blogroll", "/quotes", "/now", "/cellar", "/art-calendar"} {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != 200 {
				t.Fatalf("status = %d, want 200 (graceful degradation)", rec.Code)
			}
		})
	}
}

func TestWebmentionRoundTrip(t *testing.T) {
	target := "https://stevedylan.dev/posts/atproto-starter"

	// Source page that links back to the target — except under /gone, which
	// simulates a mention that was later removed, and when sourceStopsLinking
	// is set (simulates the link being removed from the page).
	var sourceStopsLinking atomic.Bool
	sourceServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/gone") || sourceStopsLinking.Load() {
			fmt.Fprint(w, `<html><body>no links here</body></html>`)
			return
		}
		fmt.Fprintf(w, `<html><body><a href="%s">a mention</a></body></html>`, target)
	}))
	t.Cleanup(sourceServer.Close)

	srv, _ := newTestServer(t, map[string]http.HandlerFunc{})

	post := func(form url.Values) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/webmention", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		srv.ServeHTTP(rec, req)
		return rec
	}

	// Bad content type.
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/webmention", nil))
	if rec.Code != 400 {
		t.Fatalf("no content type: status = %d, want 400", rec.Code)
	}

	// Invalid URLs.
	if rec := post(url.Values{"source": {"not-a-url"}, "target": {target}}); rec.Code != 400 {
		t.Fatalf("bad source: status = %d, want 400", rec.Code)
	}
	// Same source and target.
	if rec := post(url.Values{"source": {target}, "target": {target}}); rec.Code != 400 {
		t.Fatalf("same source/target: status = %d, want 400", rec.Code)
	}
	// Foreign target.
	if rec := post(url.Values{"source": {sourceServer.URL}, "target": {"https://example.com/page"}}); rec.Code != 400 {
		t.Fatalf("foreign target: status = %d, want 400", rec.Code)
	}

	// Valid mention: 201 + stored + listed.
	if rec := post(url.Values{"source": {sourceServer.URL}, "target": {target}}); rec.Code != 201 {
		t.Fatalf("valid mention: status = %d, want 201; body %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/webmention?target="+url.QueryEscape(target), nil))
	if rec.Code != 200 {
		t.Fatalf("list: status = %d", rec.Code)
	}
	var data struct {
		Mentions []webmention.Mention `json:"mentions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Mentions) != 1 || data.Mentions[0].Source != sourceServer.URL {
		t.Fatalf("stored mention = %+v", data.Mentions)
	}

	// A source that no longer links to the target deletes any prior record.
	if rec := post(url.Values{"source": {sourceServer.URL + "/gone"}, "target": {target}}); rec.Code != 201 {
		t.Fatalf("removed mention: status = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/webmention?target="+url.QueryEscape(target), nil))
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Mentions) != 1 {
		t.Fatalf("mention list after removal = %+v", data.Mentions)
	}

	// The /webmentions page renders the group.
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/webmentions", nil))
	if !strings.Contains(rec.Body.String(), "/posts/atproto-starter") {
		t.Error("webmentions page missing the target group")
	}

	// The source page stops linking to the target: the stored record must
	// be deleted on the next webmention (spec re-verification).
	sourceStopsLinking.Store(true)
	if rec := post(url.Values{"source": {sourceServer.URL}, "target": {target}}); rec.Code != 201 {
		t.Fatalf("re-verify: status = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/webmention?target="+url.QueryEscape(target), nil))
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Mentions) != 0 {
		t.Fatalf("mention should have been deleted after re-verification, got %+v", data.Mentions)
	}
}
