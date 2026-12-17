// I AM NOT DONE

// client.Get returns an error only when no response arrived at all: a DNS
// failure, a refused connection or a timeout. Whether the server was happy
// with the request is in the response itself: resp.StatusCode holds the
// number and resp.Status the text, such as "503 Service Unavailable".
//
// Ask yourself: Why does client.Get return no error for a 503 response?
//
// Done when: Quote returns an error that mentions the status for any answer
// other than 200 OK, and no quote.
package quote

import (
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
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
