// Sound: a Transport of its own looks at the answers. The three that would turn the POST into a GET become an error before the client sees them, so only a POST is ever sent on. CheckRedirect and the limit need no code.

package orders

import (
	"bytes"
	"cmp"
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
	own := *client
	own.Transport = onlyPost{cmp.Or[http.RoundTripper](client.Transport, http.DefaultTransport)}
	resp, err := own.Do(req)
	if err != nil {
		return fmt.Errorf("submit order: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("submit order: %s", resp.Status)
	}
	return nil
}

type onlyPost struct{ next http.RoundTripper }

func (p onlyPost) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := p.next.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	switch resp.StatusCode {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther:
		if to, err := resp.Location(); err == nil {
			resp.Body.Close()
			return nil, fmt.Errorf("%w to %s", ErrMoved, to)
		}
	}
	return resp, nil
}
