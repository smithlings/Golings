// Wrong: changes the shared client for the time of the call, a data race and a wrong policy for others.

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

	old := client.CheckRedirect
	defer func() { client.CheckRedirect = old }()
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if code := req.Response.StatusCode; code == 301 || code == 302 || code == 303 {
			return fmt.Errorf("%w to %s", ErrMoved, req.URL)
		}
		if old != nil {
			return old(req, via)
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("submit order: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("submit order: %s", resp.Status)
	}
	return nil
}
