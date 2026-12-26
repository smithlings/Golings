package c02

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Client struct {
	base string
	http *http.Client
}

func (c *Client) Battery(ctx context.Context, bike string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/battery/"+bike, nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("battery of bike %s: %s", bike, resp.Status)
	}
	defer resp.Body.Close()
	var b struct {
		Percent int `json:"percent"`
	}
	err = json.NewDecoder(resp.Body).Decode(&b)
	return b.Percent, err
}
