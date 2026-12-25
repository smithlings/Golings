// client.Get returns an error only when no response arrived at all: a DNS
// failure, a refused connection or a timeout. Whether the server was happy
// with the request is in the response itself, as a number and as text such
// as "503 Service Unavailable".
//
// Ask yourself: What would a caller do with a page that says "503 Service
// Unavailable" if it came back as the quote?
//
// Done when: Quote returns an error that mentions the status for any answer
// other than 200 OK, and no quote.
package quote

import (
	"fmt"
	"io"
	"net/http"
)

// Quote fetches the quote of the day from url.
func Quote(client *http.Client, url string) (string, error) {
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get %s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
