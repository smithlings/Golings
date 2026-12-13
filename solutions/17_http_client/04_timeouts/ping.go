// http.DefaultClient, the client behind http.Get, has no timeout. A server
// that accepts the connection and never answers hangs your program forever.
// Limit every request in two places:
//
//   - a Timeout on the *http.Client, the limit for every request it makes
//
//   - a context on the request, so the caller can cancel this one call or
//     give it a deadline, with http.NewRequestWithContext
//
//     req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
//     resp, err := client.Do(req)
//
// TODO:
//  1. Give the client from NewClient a timeout of 10 seconds.
//  2. Make Ping build its request with ctx, so it gives up when ctx does.
package ping

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// NewClient returns the client used for calls to upstream services.
func NewClient() *http.Client {
	return &http.Client{Timeout: 10 * time.Second}
}

// Ping checks that the service at url answers 200 OK.
func Ping(ctx context.Context, client *http.Client, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ping %s: %s", url, resp.Status)
	}
	return nil
}
