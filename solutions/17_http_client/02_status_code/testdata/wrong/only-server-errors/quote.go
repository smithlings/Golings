// Wrong: takes the body of a 404 for a quote.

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
	if resp.StatusCode >= 500 {
		return "", fmt.Errorf("get %s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
