// The README.md of this chapter explains the words of HTTP that you need here.
//
// An HTTP response body streams from an open connection. Until you close
// it, the client cannot reuse that connection, so a program that forgets
// leaks a connection and its goroutines on every request. Once a request
// has produced a response, the body is yours to release, however the
// function ends.
//
// Taking a *http.Client instead of calling http.Get lets the caller choose
// timeouts and transports, and lets tests watch what you do.
//
// Ask yourself: How many ways out does this function have?
//
// Done when: Fetch returns the page body and every response body it opens
// is closed by the time it returns.
package fetch

import (
	"io"
	"net/http"
)

// Fetch returns the body of the page at url.
func Fetch(client *http.Client, url string) (string, error) {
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
