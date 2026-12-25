package c05

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

func RainSoon(ctx context.Context, url string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("rain forecast: %s", resp.Status)
	}
	var f struct {
		Rain bool `json:"rain"`
	}
	err = json.NewDecoder(resp.Body).Decode(&f)
	return f.Rain, err
}
