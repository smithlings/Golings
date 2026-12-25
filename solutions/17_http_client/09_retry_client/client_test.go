package retryclient

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const url = "https://api.example.com/orders"

var errReset = errors.New("connection reset by peer")

func TestAnswerAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &service{t: t, answers: []answer{{status: 201, body: "order 7"}}}
		s.do(newRequest(t, "POST", "2 pencils"))
		s.want("order 7", nil, 1)
	})
}

func TestTriesAgain(t *testing.T) {
	for _, method := range []string{"GET", "HEAD", "OPTIONS", "PUT", "DELETE"} {
		for _, first := range []answer{{status: 429}, {status: 502}, {status: 503}, {status: 504}, {err: errReset}, {status: 200, body: "ord", breaks: true}} {
			synctest.Test(t, func(t *testing.T) {
				s := &service{t: t, answers: []answer{first, {status: 200, body: "order 7"}}}
				s.do(newRequest(t, method, ""))
				s.want("order 7", nil, 2)
			})
		}
	}
}

func TestOtherStatusEndsIt(t *testing.T) {
	for _, code := range []int{400, 404, 409, 500, 501} {
		synctest.Test(t, func(t *testing.T) {
			s := &service{t: t, answers: []answer{{status: code}, {status: 200}}}
			s.do(newRequest(t, "GET", ""))
			s.want("", &StatusError{Code: code}, 1)
		})
	}
}

func TestPostWithoutKeyIsSentOnce(t *testing.T) {
	for _, method := range []string{"POST", "PATCH"} {
		for _, first := range []answer{{status: 503, retryAfter: "1"}, {err: errReset}, {status: 200, body: "ord", breaks: true}} {
			synctest.Test(t, func(t *testing.T) {
				s := &service{t: t, answers: []answer{first, {status: 201, body: "order 8"}}}
				s.do(newRequest(t, method, "2 pencils"))
				if len(s.sent) != 1 {
					t.Errorf("a %s without an Idempotency-Key was sent %d times, want once: the first may have worked", method, len(s.sent))
				}
				switch {
				case s.err == nil:
					t.Errorf("%s failed with %v, and Do returned no error", method, first)
				case first.err != nil && !errors.Is(s.err, first.err):
					t.Errorf("Do = %v, want an error wrapping %q", s.err, first.err)
				}
			})
		}
	}
}

func TestBodyIsSentEachTime(t *testing.T) {
	for _, method := range []string{"PUT", "POST", "PATCH"} {
		synctest.Test(t, func(t *testing.T) {
			req := newRequest(t, method, "2 pencils")
			if method != "PUT" {
				req.Header.Set("Idempotency-Key", "order-7")
			}
			s := &service{t: t, answers: []answer{{status: 503}, {err: errReset}, {status: 200, body: "ord", breaks: true}, {status: 201, body: "order 7"}}}
			s.do(req)
			s.want("order 7", nil, 4)
			for i, got := range s.sent {
				if got != "2 pencils" {
					t.Errorf("attempt %d of the %s had the body %q, want %q", i+1, method, got, "2 pencils")
				}
			}
			for i, key := range s.keys {
				if method != "PUT" && key != "order-7" {
					t.Errorf("attempt %d had the Idempotency-Key %q, want the same one each time", i+1, key)
				}
			}
		})
	}
}

func TestLastErrorIsReported(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &service{t: t, answers: []answer{{status: 503}, {err: errReset}, {status: 429}, {status: 504}}}
		s.do(newRequest(t, "GET", ""))
		s.want("", &StatusError{Code: 504}, Attempts)
	})
	synctest.Test(t, func(t *testing.T) {
		s := &service{t: t, answers: []answer{{status: 503}, {status: 503}, {status: 503}, {err: errReset}}}
		s.do(newRequest(t, "GET", ""))
		s.want("", errReset, Attempts)
	})
}

func newRequest(t *testing.T, method, body string) *http.Request {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, url, r)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

// answer is what the service does with one attempt.
type answer struct {
	status     int
	retryAfter string
	body       string
	breaks     bool   // the connection breaks after body
	err        error  // there is no answer at all
	meanwhile  func() // what happens while the answer is on its way
}

func (a answer) String() string {
	switch {
	case a.err != nil:
		return a.err.Error()
	case a.breaks:
		return "an answer that breaks off"
	}
	return fmt.Sprintf("status %d", a.status)
}

// service plays its answers in order and records what it was sent. It takes
// the place of the network, so the tests run on synctest's clock.
type service struct {
	t       *testing.T
	answers []answer

	sent []string    // the body of each attempt
	keys []string    // the Idempotency-Key of each attempt
	at   []time.Time // when each attempt came
	open int         // response bodies that are not closed
	read int         // bytes read from response bodies
	late int         // attempts that began after the context had ended

	closeTakes time.Duration // how long closing a response body takes

	body []byte // what Do returned
	err  error
	end  time.Time
}

func (s *service) do(req *http.Request) {
	s.t.Helper()
	s.doWith(&Client{HTTP: &http.Client{Transport: s}}, req)
}

func (s *service) doWith(c *Client, req *http.Request) {
	s.t.Helper()
	s.body, s.err = c.Do(req)
	s.end = time.Now()
	if s.open != 0 {
		s.t.Errorf("%d of %d response bodies were left open", s.open, len(s.sent))
	}
}

func (s *service) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := req.Context().Err(); err != nil {
		s.late++
		return nil, err
	}
	sent := ""
	if req.Body != nil {
		b, err := io.ReadAll(req.Body)
		req.Body.Close()
		if err != nil {
			return nil, err
		}
		sent = string(b)
	}
	n := len(s.sent)
	if s.open > 0 {
		s.t.Errorf("attempt %d began with %d earlier response bodies still open, want 0: an open body keeps its connection during the wait", n+1, s.open)
	}
	s.sent = append(s.sent, sent)
	s.keys = append(s.keys, req.Header.Get("Idempotency-Key"))
	s.at = append(s.at, time.Now())
	if n >= len(s.answers) {
		return nil, fmt.Errorf("attempt %d was not expected", n+1)
	}
	a := s.answers[n]
	if a.meanwhile != nil {
		a.meanwhile()
	}
	if a.err != nil {
		return nil, a.err
	}
	s.open++
	resp := &http.Response{StatusCode: a.status, Header: http.Header{}, Request: req, ContentLength: -1,
		Body: &responseBody{s: s, r: strings.NewReader(a.body), breaks: a.breaks}}
	if a.retryAfter != "" {
		resp.Header.Set("Retry-After", a.retryAfter)
	}
	return resp, nil
}

func (s *service) want(body string, err error, attempts int) {
	s.t.Helper()
	if len(s.sent) != attempts {
		s.t.Errorf("after %v the request was sent %d times, want %d", s.answers[:min(len(s.sent), len(s.answers))], len(s.sent), attempts)
	}
	if status, ok := errors.AsType[*StatusError](err); ok {
		if got, ok := errors.AsType[*StatusError](s.err); !ok || got.Code != status.Code {
			s.t.Errorf("Do returned the error %v, want one that holds the last answer as a *StatusError with code %d", s.err, status.Code)
		}
		return
	}
	if !errors.Is(s.err, err) {
		s.t.Errorf("Do returned the error %v, want %v", s.err, err)
	}
	if string(s.body) != body {
		s.t.Errorf("Do returned the body %q, want %q", s.body, body)
	}
}

type responseBody struct {
	s      *service
	r      *strings.Reader
	breaks bool
	closed bool
}

func (b *responseBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	b.s.read += n
	if err == io.EOF && b.breaks {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

func (b *responseBody) Close() error {
	if !b.closed {
		b.closed = true
		time.Sleep(b.s.closeTakes)
		b.s.open--
	}
	return nil
}
