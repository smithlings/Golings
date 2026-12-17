// client.Get returns an error only when no response arrived at all: a DNS
// failure, a refused connection or a timeout. Whether the server was happy
// with the request is in resp.StatusCode, and checking it is your job:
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
