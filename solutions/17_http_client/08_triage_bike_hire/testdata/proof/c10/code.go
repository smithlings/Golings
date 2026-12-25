package c10

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) FindStations(ctx context.Context, typed string) ([]string, error) {
	resp, err := c.get(ctx, "/stations?limit=20&near="+typed)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("find stations: %s", resp.Status)
	}
	var names []string
	err = json.NewDecoder(resp.Body).Decode(&names)
	return names, err
}
