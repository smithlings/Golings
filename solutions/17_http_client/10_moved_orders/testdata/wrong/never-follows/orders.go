// Wrong: a 307 or 308 asks for the same order again, and nobody sends it.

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

	careful := *client // a copy, with the same connections
	careful.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		return keepPost(client, next, via)
	}
	resp, err := careful.Do(req)
	if err != nil {
		return fmt.Errorf("submit order: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther:
		to, err := resp.Location()
		if err != nil {
			return fmt.Errorf("submit order: %s: %w", resp.Status, err)
		}
		return fmt.Errorf("submit order: %w to %s", ErrMoved, to)
	default:
		return fmt.Errorf("submit order: %s", resp.Status)
	}
}

// keepPost never follows a redirect.
func keepPost(*http.Client, *http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}
