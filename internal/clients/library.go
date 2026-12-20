package clients

import (
	"context"
)

type Book struct {
	ID       int     `json:"id"`
	Title    string  `json:"title"`
	Authors  string  `json:"authors"`
	CoverURL *string `json:"cover_url"`
	Notes    *string `json:"notes"`
	Status   string  `json:"status"` // read | reading | shelf | wishlist
}

func (c *Clients) Books(ctx context.Context) ([]Book, error) {
	var books []Book
	if err := c.getJSON(ctx, c.cfg.Library+"/api/books?status=all", "", &books); err != nil {
		return nil, err
	}
	return books, nil
}
