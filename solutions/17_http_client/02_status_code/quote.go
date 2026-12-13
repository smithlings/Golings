// client.Get returns an error only when no response arrived at all: a DNS
// failure, a refused connection or a timeout. A 404 or a 503 is still a
// valid HTTP response, so err is nil and the body holds the server's error
// page. Check resp.StatusCode yourself.
//
//	if resp.StatusCode != http.StatusOK {
//		return fmt.Errorf("get %s: %s", url, resp.Status) // "503 Service Unavailable"
//	}
//
// TODO:
//  1. Make Quote return an error, mentioning the status, when the server
//     does not answer 200 OK. Never hand an error page back as a quote.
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
