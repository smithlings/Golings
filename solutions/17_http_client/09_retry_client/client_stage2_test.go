//go:build stage2

// Stage 2 of 4. A busy server can say when to come back, in seconds or as a date:
//
//	Retry-After: 120
//	Retry-After: Fri, 31 Dec 1999 23:59:59 GMT
//
// Before the next attempt, Do now waits for that time, and at most a second longer.
// Without a Retry-After, or with one that it cannot read, it waits 200ms as before. So it may
// with 0 and with a date in the past. The number may not even fit in an int64: a year is
// long enough.
// Only the answer to the last attempt counts, and Do does not wait when no attempt follows.
//
// If another attempt would follow and the context ends first, also while an answer is on
// its way, Do sends nothing more. It returns when the context ends, with an error wrapping
// the context's. If the wait would end after the context's deadline, it may also return at
// once, with that error or the last attempt's.

package retryclient

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestNoWaitAfterTheLastAttempt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		busy := answer{status: 503, retryAfter: "30"}
		s := &service{t: t, answers: []answer{busy, busy, busy, busy}}
		s.do(newRequest(t, "GET", ""))
		s.want("", &StatusError{Code: 503}, Attempts)
		if len(s.at) > 0 {
			if late := s.end.Sub(s.at[len(s.at)-1]); late != 0 {
				t.Errorf("Do returned %v after the last attempt, want at once: no attempt follows", late)
			}
		}
	})
}

func TestNoWaitWithoutAnotherAttempt(t *testing.T) {
	for _, tt := range []struct {
		method string
		first  answer
	}{
		{"GET", answer{status: 200}},
		{"GET", answer{status: 404, retryAfter: "30"}},
		{"POST", answer{status: 503, retryAfter: "30"}},
		{"PATCH", answer{err: errReset}},
	} {
		synctest.Test(t, func(t *testing.T) {
			s := &service{t: t, answers: []answer{tt.first}}
			s.do(newRequest(t, tt.method, ""))
			if len(s.at) == 1 && s.end != s.at[0] {
				t.Errorf("a %s got %v and is not sent again, and Do returned after %v, want at once", tt.method, tt.first, s.end.Sub(s.at[0]))
			}
		})
	}
}

func TestDeadlineEndsTheWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		testDeadline(t, "60", 5*time.Second)
	})
}

func TestVeryLongRetryAfter(t *testing.T) {
	for _, value := range []string{"10000000000", "99999999999999999999", "Fri, 31 Dec 9999 23:59:59 GMT"} {
		synctest.Test(t, func(t *testing.T) {
			testDeadline(t, value, time.Hour)
		})
	}
}

// testDeadline wants no second attempt before the deadline. Do may return then
// or, since it can work out that the wait is too long, at once.
func testDeadline(t *testing.T, retryAfter string, limit time.Duration) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), limit)
	defer cancel()
	s := &service{t: t, answers: []answer{{status: 503, retryAfter: retryAfter}, {status: 200}}}
	start := time.Now()
	s.do(newRequest(t, "GET", "").WithContext(ctx))
	if len(s.at) > 1 {
		t.Errorf("after Retry-After: %s the client came back after %v, want no attempt before the context ends after %v", retryAfter, s.at[1].Sub(s.at[0]), limit)
		return
	}
	took := s.end.Sub(start)
	if took != 0 && took != limit {
		t.Errorf("after Retry-After: %s and with a deadline after %v, Do returned after %v, want at once or at the deadline", retryAfter, limit, took)
	}
	_, isStatus := errors.AsType[*StatusError](s.err)
	if !errors.Is(s.err, context.DeadlineExceeded) && !(took == 0 && isStatus) {
		t.Errorf("Do = %v after %v, want an error wrapping context.DeadlineExceeded (or, if it returns at once, the last *StatusError)", s.err, took)
	}
}

func TestCancelEndsTheWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		time.AfterFunc(5*time.Second, cancel)
		s := &service{t: t, answers: []answer{{status: 503, retryAfter: "60"}, {status: 200}}}
		start := time.Now()
		s.do(newRequest(t, "GET", "").WithContext(ctx))
		if !errors.Is(s.err, context.Canceled) {
			t.Errorf("Do = %v when the context was cancelled during a wait, want an error wrapping context.Canceled", s.err)
		}
		if took := s.end.Sub(start); took != 5*time.Second {
			t.Errorf("the context was cancelled after 5s and Do returned after %v, want it to return at that moment", took)
		}
	})
}

func TestCancelWhileTheAnswerArrives(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		s := &service{t: t, answers: []answer{{status: 503, retryAfter: "60", meanwhile: cancel}, {status: 200}}}
		s.do(newRequest(t, "GET", "").WithContext(ctx))
		if !errors.Is(s.err, context.Canceled) {
			t.Errorf("Do = %v when the context was cancelled while a 503 arrived, want an error wrapping context.Canceled", s.err)
		}
		if took := s.end.Sub(s.at[0]); took != 0 {
			t.Errorf("the context was cancelled while a 503 arrived, and Do returned %v later, want at once", took)
		}
		if n := len(s.sent) - 1 + s.late; n != 0 {
			t.Errorf("%d more attempt(s) began after the context was cancelled, want none", n)
		}
	})
}

func TestDeadlineWithTimeToSpare(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		s := &service{t: t, answers: []answer{{status: 503, retryAfter: "7"}, {status: 200, body: "order 7"}}}
		s.do(newRequest(t, "GET", "").WithContext(ctx))
		s.want("order 7", nil, 2)
	})
}

func TestRetryAfter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &service{t: t, answers: []answer{
			{status: 503, retryAfter: "7"},
			{status: 429, retryAfter: time.Now().Add(time.Minute).UTC().Format(http.TimeFormat)},
			{status: 200},
		}}
		s.do(newRequest(t, "GET", ""))
		s.want("", nil, 3)
		waits := s.waits()
		if len(waits) != 2 {
			return
		}
		if waits[0] < 7*time.Second || waits[0] > 8*time.Second {
			t.Errorf("after Retry-After: 7 the client waited %v, want 7s to 8s", waits[0])
		}
		// The date was a minute after the start of the test.
		if at := waits[0] + waits[1]; at < time.Minute || at > time.Minute+time.Second {
			t.Errorf("Retry-After was a date one minute after the start, and the client came back after %v, want 1m0s to 1m1s", at)
		}
	})
}

func TestOldRetryAfterDoesNotCount(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &service{t: t, answers: []answer{{status: 503, retryAfter: "7"}, {status: 503}, {err: errReset}, {status: 200}}}
		s.do(newRequest(t, "GET", ""))
		s.want("", nil, 4)
		for i, w := range s.waits() {
			if limit := 200 * time.Millisecond << i; i > 0 && w > limit {
				t.Errorf("the first answer had Retry-After: 7 and answer %d had none, and the client waited %v after it, want at most %v", i+1, w, limit)
			}
		}
	})
}

func TestRetryAfterWithoutAUse(t *testing.T) {
	for _, tt := range []struct {
		value string
		limit time.Duration
	}{
		{"soon", 200 * time.Millisecond},
		{"7 seconds", 200 * time.Millisecond},
		{"1.5", 200 * time.Millisecond},
		{"0", time.Second},
		{"Fri, 31 Dec 1999 23:59:59 GMT", time.Second}, // synctest's clock starts in 2000
	} {
		synctest.Test(t, func(t *testing.T) {
			s := &service{t: t, answers: []answer{{status: 503, retryAfter: tt.value}, {status: 200}}}
			s.do(newRequest(t, "GET", ""))
			s.want("", nil, 2)
			for _, w := range s.waits() {
				if w > tt.limit {
					t.Errorf("after Retry-After: %s, the client waited %v, want at most %v", tt.value, w, tt.limit)
				}
			}
		})
	}
}

// Two requests share a Client and get their answers at the same moment.
// Closing a body takes a millisecond here, so that each request has seen its
// own Retry-After before either of them waits.
func TestSharedClient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		all := services{}
		c := &Client{HTTP: &http.Client{Transport: all}}
		seconds := map[string]int{"/orders": 7, "/invoices": 60}
		for path, n := range seconds {
			all[path] = &service{t: t, closeTakes: time.Millisecond, answers: []answer{{status: 503, retryAfter: strconv.Itoa(n)}, {status: 200, body: path}}}
		}
		var wg sync.WaitGroup
		for path, s := range all {
			req := newRequest(t, "GET", "")
			req.URL.Path = path
			wg.Go(func() { s.doWith(c, req) })
		}
		wg.Wait()
		for path, s := range all {
			s.want(path, nil, 2)
			least := time.Duration(seconds[path]) * time.Second
			for _, w := range s.waits() {
				if w < least || w > least+time.Second+s.closeTakes {
					t.Errorf("two requests shared a Client, and the one with Retry-After: %d waited %v, want %v to %v", seconds[path], w, least, least+time.Second)
				}
			}
		}
	})
}

// services gives each path a service of its own.
type services map[string]*service

func (all services) RoundTrip(req *http.Request) (*http.Response, error) {
	return all[req.URL.Path].RoundTrip(req)
}

// waits returns the times between the attempts.
func (s *service) waits() []time.Duration {
	var out []time.Duration
	for i := 1; i < len(s.at); i++ {
		out = append(out, s.at[i].Sub(s.at[i-1]))
	}
	return out
}
