// Command send-webmentions scans each built blog post for outbound links,
// discovers each target's webmention endpoint, and POSTs source+target.
// Run it after `-mode build`. A source->target pair is only sent once;
// the state file records what has been sent.
//
// Usage: go run ./cmd/send-webmentions [--dry]
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"go.stevedylan.dev/internal/config"
	"go.stevedylan.dev/internal/render"
)

const (
	site     = "https://stevedylan.dev"
	siteHost = "stevedylan.dev"
	stateDir = "scripts"
)

var dry = len(os.Args) > 1 && os.Args[1] == "--dry"

type sentState map[string]string // "source|target" -> ISO timestamp

func loadState(path string) (sentState, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return sentState{}, nil
	}
	if err != nil {
		return nil, err
	}
	var state sentState
	return state, json.Unmarshal(b, &state)
}

func saveState(path string, state sentState) error {
	b, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// sourceURLFor maps a built path back to the post's public URL.
func sourceURLFor(path string) string {
	slug := strings.TrimPrefix(strings.TrimSuffix(path, "/index.html"), "dist/posts/")
	return site + "/posts/" + slug
}

// extractArticle grabs only the article body (between the prose container
// and the Webmentions section) so nav/header/footer links are ignored.
func extractArticle(html string) string {
	start := strings.Index(html, "prose-cactus")
	end := strings.Index(html, `id="webmentions"`)
	if start == -1 {
		return ""
	}
	if end == -1 {
		return html[start:]
	}
	return html[start:end]
}

var hrefRe = regexp.MustCompile(`href="(https?://[^"]+)"`)

func extractTargets(articleHTML string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range hrefRe.FindAllStringSubmatch(articleHTML, -1) {
		u, err := url.Parse(m[1])
		if err != nil || u.Host == siteHost {
			continue // skip malformed URLs and self-links
		}
		u.Fragment = "" // normalize away fragments
		h := u.String()
		if !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	sort.Strings(out)
	return out
}

var (
	linkHeaderRelRe = regexp.MustCompile(`rel=["']?([^"';]+)["']?`)
	linkHeaderURLRe = regexp.MustCompile(`^<([^>]+)>`)
	htmlTagRe       = regexp.MustCompile(`(?i)<(?:link|a)[^>]+rel=["'][^"']*\bwebmention\b[^"']*["'][^>]*>`)
	hrefAttrRe      = regexp.MustCompile(`(?i)href=["']([^"']+)["']`)
)

// discoverEndpoint finds the target's webmention endpoint via the Link
// header first, then a <link>/<a rel="webmention"> in the body.
func discoverEndpoint(client *http.Client, target string) string {
	res, err := client.Get(target)
	if err != nil || res.StatusCode < 200 || res.StatusCode >= 300 {
		return ""
	}
	defer res.Body.Close()
	finalURL := res.Request.URL.String()

	// 1. Link header: Link: <url>; rel="webmention"
	if linkHeader := res.Header.Get("Link"); linkHeader != "" {
		for _, part := range strings.Split(linkHeader, ",") {
			seg := strings.TrimSpace(part)
			if rel := linkHeaderRelRe.FindStringSubmatch(seg); rel != nil && strings.Contains(rel[1], "webmention") {
				if u := linkHeaderURLRe.FindStringSubmatch(seg); u != nil {
					return absoluteURL(u[1], finalURL)
				}
			}
		}
	}

	// 2. HTML <link>/<a rel="webmention" href="...">
	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return ""
	}
	if tag := htmlTagRe.Find(body); tag != nil {
		if href := hrefAttrRe.FindSubmatch(tag); href != nil {
			return absoluteURL(string(href[1]), finalURL)
		}
	}
	return ""
}

func absoluteURL(href, base string) string {
	u, err := url.Parse(href)
	if err != nil {
		return href
	}
	b, err := url.Parse(base)
	if err != nil {
		return href
	}
	return b.ResolveReference(u).String()
}

func sendWebmention(client *http.Client, endpoint, source, target string) bool {
	form := url.Values{"source": {source}, "target": {target}}
	res, err := client.PostForm(endpoint, form)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode >= 200 && res.StatusCode < 300
}

type sourceSet struct {
	url     string
	targets []string
}

// gatherBlogSources scans the built HTML article bodies.
func gatherBlogSources() ([]sourceSet, error) {
	var sources []sourceSet
	posts, err := filepath.Glob("dist/posts/*/index.html")
	if err != nil {
		return nil, err
	}
	for _, path := range posts {
		html, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		sources = append(sources, sourceSet{
			url:     sourceURLFor(path),
			targets: extractTargets(extractArticle(string(html))),
		})
	}
	return sources, nil
}

// gatherNowSources fetches markdown from the posts API and renders to HTML.
func gatherNowSources(client *http.Client, postsAPI string) []sourceSet {
	res, err := client.Get(postsAPI + "/api/posts")
	if err != nil || res.StatusCode < 200 || res.StatusCode >= 300 {
		fmt.Println("could not reach now posts API; skipping /now")
		return nil
	}
	defer res.Body.Close()
	var data struct {
		Posts []struct {
			Slug    string  `json:"slug"`
			Content *string `json:"content"`
		} `json:"posts"`
	}
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil
	}
	md := render.NewPlain()
	var sources []sourceSet
	for _, post := range data.Posts {
		content := ""
		if post.Content != nil {
			content = *post.Content
		}
		var sb strings.Builder
		_ = md.MarkdownTo(&sb, []byte(content))
		sources = append(sources, sourceSet{
			url:     site + "/now/" + post.Slug,
			targets: extractTargets(sb.String()),
		})
	}
	return sources
}

func main() {
	client := &http.Client{
		Timeout: 15 * time.Second,
	}
	statePath := filepath.Join(stateDir, ".webmention-sent.json")
	state, err := loadState(statePath)
	if err != nil {
		fatal(err)
	}

	blogSources, err := gatherBlogSources()
	if err != nil {
		fatal(err)
	}
	postsAPI := config.LoadServices().Posts
	sources := append(blogSources, gatherNowSources(client, postsAPI)...)

	sent, skipped, noEndpoint := 0, 0, 0
	for _, src := range sources {
		for _, target := range src.targets {
			key := src.url + "|" + target
			if _, ok := state[key]; ok {
				skipped++
				continue
			}
			endpoint := discoverEndpoint(client, target)
			if endpoint == "" {
				noEndpoint++
				continue
			}
			if dry {
				fmt.Printf("[dry] would send %s -> %s @ %s\n", src.url, target, endpoint)
				continue
			}
			if sendWebmention(client, endpoint, src.url, target) {
				state[key] = time.Now().UTC().Format(time.RFC3339Nano)
				sent++
				fmt.Printf("sent %s -> %s\n", src.url, target)
			} else {
				fmt.Printf("failed %s -> %s @ %s\n", src.url, target, endpoint)
			}
		}
	}

	if !dry {
		if err := saveState(statePath, state); err != nil {
			fatal(err)
		}
	}
	fmt.Printf("\nDone. sent=%d skipped=%d no-endpoint=%d\n", sent, skipped, noEndpoint)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
