// Go 1.27 added httptest.NewTestServer. It serves a handler over an
// in-memory network, closes itself when the test ends, and fails the test
// if the handler panics. The server is reachable only through srv.Client(),
// and requests sent with that client reach it whatever host the URL names.
//
//	srv := httptest.NewTestServer(t, handler)
//	client := srv.Client()
//
// That only works if the code under test sends requests through the client
// it is given. Code that calls http.Get always uses http.DefaultClient, so
// neither a test nor a caller who needs a timeout or a proxy can swap in
// another client.
//
// Done when: Healthy returns nil for a 200 from the server behind client,
// an error for any other status, and an error when ctx is cancelled, before
// the request or while it waits for the answer.
package status

import (
	"context"
	"fmt"
	"net/http"
)

// Healthy reports whether GET baseURL+"/healthz" answers 200 OK.
func Healthy(ctx context.Context, client *http.Client, baseURL string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/healthz", nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz: status %d", resp.StatusCode)
	}
	return nil
}
