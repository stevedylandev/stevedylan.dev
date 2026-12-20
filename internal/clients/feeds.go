package clients

import (
	"context"
	"sort"
	"strings"
)

type Feed struct {
	Title      string  `json:"title"`
	SiteURL    string  `json:"site_url"`
	FaviconURL *string `json:"favicon_url"`
}

func (c *Clients) Subscriptions(ctx context.Context) ([]Feed, error) {
	var data struct {
		Subscriptions []Feed `json:"subscriptions"`
	}
	if err := c.getJSON(ctx, c.cfg.Feeds+"/api/subscriptions", "", &data); err != nil {
		return nil, err
	}
	sort.SliceStable(data.Subscriptions, func(i, j int) bool {
		a, b := strings.ToLower(data.Subscriptions[i].Title), strings.ToLower(data.Subscriptions[j].Title)
		return a < b
	})
	return data.Subscriptions, nil
}
