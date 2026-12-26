// Services restart, and for a moment they answer 503 or nothing at all. A
// client that tries again hides this from its users. Done carelessly it makes
// things worse: a payment is made twice, or a thousand clients come back in
// the same second and knock the service over once more.
//
// So a retry has questions to answer. May this request arrive twice? A GET
// may, and so may PUT and DELETE, which set or remove one thing. A POST may
// only if it carries an Idempotency-Key header, by which the server knows a
// repeat. And what is left of the request? A body is a stream that has been
// read once it has been sent. http.NewRequest keeps a way to start again, in
// Request.GetBody, for a body made from bytes or a string. net/http uses it to
// repeat some requests by itself, when a connection that it kept open turns
// out to be dead. It does not do that on a new connection or after a 503.
//
// Retry in one layer only. If the caller of this client retries as well, the
// attempts multiply, as in 25_instinct/06_stacked_retries.
//
// This exercise comes in four stages. The runner shows the next stage once
// the current one passes. A colleague wrote the client below. It got through a
// restart in a demo, with GET requests and small answers.
//
// Ask yourself: The first attempt may have worked, with only its answer lost.
// What does the second one do then?
//
// Done when: Client.Do returns the body of a 2xx answer, and
//   - tries up to Attempts times when there is no answer, when the answer
//     breaks off, or when the status is 429, 502, 503 or 504. Any other status
//     ends it at once,
//   - sends POST and PATCH only once, unless they have an Idempotency-Key,
//   - sends the whole body each time. (Request bodies come from
//     http.NewRequest, so GetBody is set.)
//   - reports the last attempt when it gives up: errors.AsType finds its
//     *StatusError, or errors.Is the network error,
//   - closes each response body before the next attempt,
//   - works for many goroutines that share one Client.
//
// Stages 2 to 4 follow. The runner shows them when you get there.
package retryclient

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const Attempts = 4 // how often a request is sent at most

// StatusError is an answer with a status other than 2xx.
type StatusError struct {
	Code int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("status %d %s", e.Code, http.StatusText(e.Code))
}

// Client sends requests and repeats them when that is safe and may help.
type Client struct {
	HTTP *http.Client
}

// Do sends req and returns the body of the answer.
func (c *Client) Do(req *http.Request) ([]byte, error) {
	for attempt := 1; ; attempt++ {
		body, err := c.send(req)
		if err == nil {
			return body, nil
		}
		if attempt == Attempts || !mayRepeat(req) || !mayHelp(err) {
			return nil, fmt.Errorf("%s %s, attempt %d: %w", req.Method, req.URL, attempt, err)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// send makes one attempt.
func (c *Client) send(req *http.Request) ([]byte, error) {
	if req.GetBody != nil {
		fresh, err := req.GetBody()
		if err != nil {
			return nil, err
		}
		req = req.Clone(req.Context())
		req.Body = fresh
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return nil, &StatusError{Code: resp.StatusCode}
	}
	return io.ReadAll(resp.Body)
}

// mayRepeat reports whether req may arrive twice.
func mayRepeat(req *http.Request) bool {
	switch req.Method {
	case "", http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPut, http.MethodDelete:
		return true
	}
	return req.Header.Get("Idempotency-Key") != ""
}

// mayHelp reports whether another attempt can end differently.
func mayHelp(err error) bool {
	status, ok := errors.AsType[*StatusError](err)
	if !ok {
		return true // no answer, or one that broke off
	}
	switch status.Code {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}
