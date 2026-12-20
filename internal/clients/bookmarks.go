package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Link struct {
	ID         int     `json:"id"`
	ShortID    string  `json:"short_id"`
	Title      string  `json:"title"`
	URL        string  `json:"url"`
	CategoryID int     `json:"category_id"`
	CreatedAt  int64   `json:"created_at"`
	FaviconURL *string `json:"favicon_url"`
}

type BookmarkCategory struct {
	Name  string
	Links []Link
}

// BookmarkCategories returns grouped links. The upstream JSON is a map of
// category -> links; it is decoded as a token stream because Go maps are
// unordered and the category order must match the upstream key order.
func (c *Clients) BookmarkCategories(ctx context.Context) ([]BookmarkCategory, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.Bookmarks+"/api/links", nil)
	if err != nil {
		return nil, err
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("API returned %d", res.StatusCode)
	}

	var cats []BookmarkCategory
	dec := json.NewDecoder(res.Body)
	if err := expectToken(dec, json.Delim('{')); err != nil {
		return nil, err
	}
	for dec.More() {
		key, err := nextStringToken(dec)
		if err != nil {
			return nil, err
		}
		var links []Link
		if err := dec.Decode(&links); err != nil {
			return nil, err
		}
		cats = append(cats, BookmarkCategory{Name: key, Links: links})
	}
	if err := expectToken(dec, json.Delim('}')); err != nil {
		return nil, err
	}
	return cats, nil
}

func expectToken(dec *json.Decoder, want json.Delim) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if d, ok := tok.(json.Delim); !ok || d != want {
		return fmt.Errorf("unexpected JSON token %v", tok)
	}
	return nil
}

func nextStringToken(dec *json.Decoder) (string, error) {
	tok, err := dec.Token()
	if err != nil {
		return "", err
	}
	s, ok := tok.(string)
	if !ok {
		return "", fmt.Errorf("unexpected JSON token %v", tok)
	}
	return s, nil
}
