package clients

import (
	"context"
)

type Quote struct {
	Text   string  `json:"text"`
	Author string  `json:"author"`
	Source *string `json:"source"`
}

func (c *Clients) QuoteToday(ctx context.Context) (*Quote, error) {
	var q Quote
	if err := c.getJSON(ctx, c.cfg.Quotes+"/api/quotes/today", "", &q); err != nil {
		return nil, err
	}
	return &q, nil
}
