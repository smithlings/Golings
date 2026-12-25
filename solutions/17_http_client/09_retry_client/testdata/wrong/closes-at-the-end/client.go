// Wrong: the bodies stay open until Do returns, so each wait keeps a connection.

package retryclient

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

const (
	Attempts = 4       // how often a request is sent at most
	MaxBody  = 1 << 20 // the largest answer that Do accepts, in bytes
)

// ErrTooLarge means that a 2xx answer was longer than MaxBody.
var ErrTooLarge = errors.New("response too large")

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
	ctx := req.Context()
	backoff := 200 * time.Millisecond
	var bodies []io.Closer
	defer func() {
		for _, b := range bodies {
			b.Close()
		}
	}()
	for attempt := 1; ; attempt++ {
		body, retryAfter, err := c.send(req, &bodies)
		if err == nil {
			return body, nil
		}
		if attempt == Attempts || !mayRepeat(req) || !mayHelp(err) {
			return nil, fmt.Errorf("%s %s, attempt %d: %w", req.Method, req.URL, attempt, err)
		}

		wait := rand.N(backoff)
		backoff *= 2
		if retryAfter > 0 {
			wait = retryAfter + rand.N(time.Second)
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, fmt.Errorf("%s %s: %w (last error: %v)", req.Method, req.URL, ctx.Err(), err)
		}
	}
}

// send makes one attempt. retryAfter is 0 if the server did not ask for a wait.
func (c *Client) send(req *http.Request, bodies *[]io.Closer) (body []byte, retryAfter time.Duration, err error) {
	if req.GetBody != nil {
		fresh, err := req.GetBody()
		if err != nil {
			return nil, 0, err
		}
		req = req.Clone(req.Context())
		req.Body = fresh
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	*bodies = append(*bodies, resp.Body)
	if resp.StatusCode/100 != 2 {
		return nil, parseRetryAfter(resp.Header.Get("Retry-After")), &StatusError{Code: resp.StatusCode}
	}
	// One byte more than allowed tells a full answer from one that is too long.
	body, err = io.ReadAll(io.LimitReader(resp.Body, MaxBody+1))
	if err != nil {
		return nil, 0, err
	}
	if len(body) > MaxBody {
		return nil, 0, ErrTooLarge
	}
	return body, 0, nil
}

// longest is the largest Retry-After that counts. Adding to a much larger
// time.Duration would overflow.
const longest = 365 * 24 * time.Hour

// parseRetryAfter returns 0 for a header that is missing, wrong or in the past.
func parseRetryAfter(value string) time.Duration {
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err == nil || errors.Is(err, strconv.ErrRange) { // out of range, seconds is the largest int64
		return time.Duration(min(max(seconds, 0), int64(longest/time.Second))) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil {
		return min(max(time.Until(at), 0), longest)
	}
	return 0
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
	if errors.Is(err, ErrTooLarge) {
		return false
	}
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
