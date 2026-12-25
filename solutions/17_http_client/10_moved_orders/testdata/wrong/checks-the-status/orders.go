// Wrong: the page for visitors is a 200 too.

package orders

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// Order is what the bakery needs for one day.
type Order struct {
	Day   string `json:"day"`
	Sacks int    `json:"sacks"`
}

// ErrMoved means that the mill has a new address and did not take the order.
var ErrMoved = errors.New("the address has moved")

// Submit sends o to the mill at url.
func Submit(ctx context.Context, client *http.Client, url string, o Order) error {
	payload, err := json.Marshal(o)
	if err != nil {
		return fmt.Errorf("submit order: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("submit order: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("submit order: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusMovedPermanently, http.StatusFound:
		to, err := resp.Location()
		if err != nil {
			return fmt.Errorf("submit order: %w: %w", ErrMoved, err)
		}
		return fmt.Errorf("submit order: %w to %s", ErrMoved, to)
	default:
		return fmt.Errorf("submit order: %s", resp.Status)
	}
}
