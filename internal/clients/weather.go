package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Weather is the only external (non-self-hosted) dependency: the NWS
// hourly forecast at the configured grid point. Cached 30 minutes to
// respect the NWS usage policy.

const (
	weatherStation  = "MRX"
	weatherGridXY   = "23,5"
	weatherLocation = "Lookout Mountain, TN"
)

type weatherCache struct {
	mu      sync.Mutex
	value   string
	expires time.Time
}

var weather weatherCache

func (c *Clients) Weather(ctx context.Context) (string, error) {
	weather.mu.Lock()
	if weather.value != "" && time.Now().Before(weather.expires) {
		v := weather.value
		weather.mu.Unlock()
		return v, nil
	}
	weather.mu.Unlock()

	url := fmt.Sprintf("https://api.weather.gov/gridpoints/%s/%s/forecast/hourly", weatherStation, weatherGridXY)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/geo+json")
	req.Header.Set("User-Agent", "(stevedylan.dev, contact@stevedylan.dev)")
	res, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("weather API returned %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return "", err
	}
	var forecast struct {
		Properties struct {
			Periods []struct {
				ShortForecast string `json:"shortForecast"`
				Temperature   int    `json:"temperature"`
			} `json:"periods"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(body, &forecast); err != nil {
		return "", err
	}
	if len(forecast.Properties.Periods) == 0 {
		return "", fmt.Errorf("no forecast periods")
	}
	p := forecast.Properties.Periods[0]
	value := fmt.Sprintf("%s,%d,%s", p.ShortForecast, p.Temperature, weatherLocation)

	weather.mu.Lock()
	weather.value, weather.expires = value, time.Now().Add(30*time.Minute)
	weather.mu.Unlock()
	return value, nil
}
