// I AM NOT DONE

// Client looks items up in a catalogue service over HTTP. Get returns the
// item's text, or an error that says why it could not: the item does not
// exist (404) or the service is rate limiting us (429). GetOrDefault is for
// callers that can live without an item and want a fallback text.
//
// Against a service where an item is missing, GetOrDefault returns an error
// instead of the fallback. An idea from an earlier chapter is wrong in this
// code.
//
// Done when:
//
//   - For a 404, the error from Get on a Client matches ErrNotFound with
//     errors.Is.
//   - For a 429, it matches ErrRateLimited.
//   - GetOrDefault returns the fallback for a missing item.
//   - GetOrDefault still returns the error for a rate limit or any other
//     failure.
package items

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

var (
	ErrNotFound    = errors.New("item not found")
	ErrRateLimited = errors.New("rate limited")
)

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// Get fetches the text of an item.
func (c *Client) Get(ctx context.Context, id string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/items/"+url.PathEscape(id), nil)
	if err != nil {
		return "", err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("get item %s: %w", id, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", fmt.Errorf("get item %s: %w", id, err)
		}
		return string(body), nil
	case http.StatusNotFound:
		return "", fmt.Errorf("get item %s: %w", id, ErrNotFound)
	case http.StatusTooManyRequests:
		return "", fmt.Errorf("get item %s: %w", id, ErrRateLimited)
	}
	return "", fmt.Errorf("get item %s: unexpected status %s", id, resp.Status)
}

// GetOrDefault returns fallback when the item does not exist.
func (c *Client) GetOrDefault(ctx context.Context, id, fallback string) (string, error) {
	text, err := c.Get(ctx, id)
	if err == ErrNotFound {
		return fallback, nil
	}
	if err != nil {
		return "", err
	}
	return text, nil
}
