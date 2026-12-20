// Package clients holds typed HTTP clients for the self-hosted services
// that back the SSR pages.
package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.stevedylan.dev/internal/config"
)

// ErrNotFound reports an upstream 404.
var ErrNotFound = fmt.Errorf("not found")

type Clients struct {
	http *http.Client
	cfg  config.Services
}

func New(cfg config.Services) *Clients {
	return &Clients{
		http: &http.Client{Timeout: 5 * time.Second},
		cfg:  cfg,
	}
}

func (c *Clients) getJSON(ctx context.Context, url string, accept string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("API returned %d", res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(out)
}
