package c07

import (
	"context"
	"encoding/json"
	"fmt"
)

func (c *Client) FreeBikes(ctx context.Context, station string) (int, error) {
	resp, err := c.get(ctx, "/stations/"+station)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var s struct {
		Free int `json:"free"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
		return 0, fmt.Errorf("station %s: %w", station, err)
	}
	return s.Free, nil
}
