// http.DefaultClient, the client behind http.Get, has no timeout. A server
// that accepts the connection and never answers hangs your program forever.
// Limit every request in two places:
//
//   - on the client, as a limit for every request it makes
//
//   - on the request, through a context, so the caller can cancel this one
//     call or give it a deadline. A request built without one carries
//     context.Background, which never ends.
//
// Ask yourself: If the client gives up after 10 seconds and ctx after 2, when
// does the request end?
//
// Done when: NewClient's client gives up on any request after 10 seconds,
// and Ping returns context.DeadlineExceeded as soon as ctx expires.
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
