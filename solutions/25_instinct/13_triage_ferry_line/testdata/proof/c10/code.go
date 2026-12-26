package c10

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) Waves(ctx context.Context, harbour string) (float64, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.url+"/waves/"+harbour, nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("waves at %s: %s", harbour, resp.Status)
	}
	defer resp.Body.Close()
	var waves struct{ Metres float64 }
	if err := json.NewDecoder(resp.Body).Decode(&waves); err != nil {
		return 0, fmt.Errorf("waves at %s: %w", harbour, err)
	}
	return waves.Metres, nil
}

type Client struct {
	url  string
	http *http.Client
}
