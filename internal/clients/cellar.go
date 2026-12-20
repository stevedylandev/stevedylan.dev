package clients

import (
	"context"
	"fmt"
)

type Wine struct {
	ShortID    string  `json:"short_id"`
	Name       string  `json:"name"`
	Origin     *string `json:"origin"`
	Grape      *string `json:"grape"`
	Notes      *string `json:"notes"`
	Background *string `json:"background"`
	Wishlist   bool    `json:"wishlist"`
	HasImage   bool    `json:"has_image"`
}

func (c *Clients) Wines(ctx context.Context) ([]Wine, error) {
	var wines []Wine
	if err := c.getJSON(ctx, c.cfg.Cellar+"/api/wines", "", &wines); err != nil {
		return nil, err
	}
	return wines, nil
}

func (c *Clients) Wine(ctx context.Context, shortID string) (*Wine, error) {
	var w Wine
	url := fmt.Sprintf("%s/api/wines/%s", c.cfg.Cellar, pathEscape(shortID))
	if err := c.getJSON(ctx, url, "", &w); err != nil {
		return nil, err
	}
	return &w, nil
}
