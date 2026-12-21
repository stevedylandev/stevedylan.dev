package clients

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// NowPost is one micro post from the posts API backing the /now page.
type NowPost struct {
	ShortID         string  `json:"short_id"`
	Title           *string `json:"title"`
	Slug            string  `json:"slug"`
	CanonicalURL    *string `json:"canonical_url"`
	PublishedDate   *string `json:"published_date"`
	MetaDescription *string `json:"meta_description"`
	MetaImage       *string `json:"meta_image"`
	Lang            string  `json:"lang"`
	Tags            *string `json:"tags"`
	Content         string  `json:"content"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
	Weather         *string `json:"weather"`
}

func (c *Clients) NowPosts(ctx context.Context) ([]NowPost, error) {
	var data struct {
		Posts []NowPost `json:"posts"`
	}
	if err := c.getJSON(ctx, c.cfg.Posts+"/api/posts?limit=15", "", &data); err != nil {
		return nil, err
	}
	sort.SliceStable(data.Posts, func(i, j int) bool {
		return nowPostTime(data.Posts[i]).After(nowPostTime(data.Posts[j]))
	})
	return data.Posts, nil
}

func (c *Clients) NowPost(ctx context.Context, slug string) (*NowPost, error) {
	var p NowPost
	url := fmt.Sprintf("%s/api/posts/%s", c.cfg.Posts, pathEscape(slug))
	if err := c.getJSON(ctx, url, "", &p); err != nil {
		return nil, err
	}
	return &p, nil
}

func nowPostTime(p NowPost) time.Time {
	if p.PublishedDate == nil {
		return time.Time{}
	}
	if t, err := time.Parse(time.RFC3339, *p.PublishedDate); err == nil {
		return t
	}
	return time.Time{}
}

func pathEscape(s string) string {
	repl := strings.NewReplacer("/", "%2F", "?", "%3F", "#", "%23")
	return repl.Replace(s)
}
