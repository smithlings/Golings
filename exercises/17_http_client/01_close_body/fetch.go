// I AM NOT DONE

// An HTTP response body streams from an open connection. Until you close
// it, the client cannot reuse that connection, so a program that forgets
// leaks a connection and its goroutines on every request. As soon as the
// error check passes, defer resp.Body.Close().
//
//	resp, err := client.Get(url)
//	if err != nil {
//		return err
//	}
//	defer resp.Body.Close()
//
// Taking a *http.Client instead of calling http.Get lets the caller choose
// timeouts and transports, and lets tests watch what you do.
//
// TODO:
//  1. Close the response body in Fetch.
//
// Ask yourself: What happens to the connection if this function returns early
// without closing the body?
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
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
