package lastorders

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Inside synctest the clock of the test runs only when everybody waits. The seconds below take no real time.
const (
	notice = 5 * time.Second
	limit  = 25 * time.Second
	blink  = 50 * time.Millisecond // the server may need that long to notice something
)

// memory is a listener whose connections are pipes, so the tests need no network.
type memory struct {
	conns  chan net.Conn
	closed chan struct{}
	once   sync.Once
	mu     sync.Mutex
	all    []net.Conn
}

func newMemory() *memory { return &memory{conns: make(chan net.Conn), closed: make(chan struct{})} }

func (m *memory) Accept() (net.Conn, error) {
	select {
	case c := <-m.conns:
		return c, nil
	case <-m.closed:
		return nil, net.ErrClosed
	}
}
func (m *memory) Close() error   { m.once.Do(func() { close(m.closed) }); return nil }
func (m *memory) Addr() net.Addr { return &net.TCPAddr{} }

func (m *memory) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	here, there := net.Pipe()
	m.mu.Lock()
	m.all = append(m.all, here, there)
	m.mu.Unlock()
	select {
	case m.conns <- there:
		return here, nil
	case <-m.closed:
		return nil, errors.New("connection refused")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// shop is a running program with its customers.
type shop struct {
	t       *testing.T
	net     *memory
	jobs    *Jobs
	stop    context.CancelFunc
	stopped time.Time
	result  chan error
	ended   time.Time // when Run returned
	printed []string
	mu      sync.Mutex
	release chan struct{} // ends what hangs, when the test is over
}

// open starts Run with a shop. An order takes as long as "takes" says until it is answered, and the printing of it
// as long as "prints".
func open(t *testing.T) *shop {
	s := &shop{t: t, net: newMemory(), jobs: NewJobs(), result: make(chan error, 1), release: make(chan struct{})}
	ctx, stop := context.WithCancel(t.Context())
	s.stop = func() { s.stopped = time.Now(); stop() }
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders/{shirt}", func(w http.ResponseWriter, r *http.Request) {
		s.pause(context.Background(), r.FormValue("takes"))
		shirt := r.PathValue("shirt")
		if !s.jobs.Add(func(ctx context.Context) {
			word := "printed"
			if !s.pause(ctx, r.FormValue("prints")) {
				word = "given up"
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			s.printed = append(s.printed, shirt+" "+word)
		}) {
			http.Error(w, "we are closing", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, "thank you")
	})
	go func() {
		err := Run(ctx, s.net, mux, s.jobs, Timing{Notice: notice, Limit: limit})
		s.ended = time.Now()
		s.result <- err
	}()
	return s
}

// close ends everything that is left, so that a failed test ends too.
func (s *shop) close() {
	s.stop()
	close(s.release)
	s.net.Close()
	s.net.mu.Lock()
	for _, c := range s.net.all {
		c.Close()
	}
	s.net.mu.Unlock()
	s.jobs.Close(s.t.Context())
	time.Sleep(time.Minute) // Shutdown looks only now and then whether it is over
}

// pause waits for a time such as "3s", and reports whether ctx was alive until then.
func (s *shop) pause(ctx context.Context, text string) bool {
	d, _ := time.ParseDuration(text)
	select {
	case <-time.After(d):
		return true
	case <-ctx.Done():
		return false
	case <-s.release:
		return false
	}
}

type answer struct {
	status int
	text   string
	err    error
}

// ask sends one request on a connection of its own.
func (s *shop) ask(method, path string) answer {
	client := &http.Client{Transport: &http.Transport{DialContext: s.net.dial, DisableKeepAlives: true}}
	req, err := http.NewRequest(method, "http://shop"+path, nil)
	if err != nil {
		return answer{err: err}
	}
	res, err := client.Do(req)
	if err != nil {
		return answer{err: err}
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	return answer{res.StatusCode, strings.TrimSpace(string(body)), err}
}

func (s *shop) later(method, path string) <-chan answer {
	got := make(chan answer, 1)
	go func() { got <- s.ask(method, path) }()
	synctest.Wait()
	return got
}

func (s *shop) expect(when string, got answer, status int) {
	s.t.Helper()
	if got.err != nil || got.status != status {
		s.t.Errorf("%s: status %d %q, error %v, want status %d", when, got.status, got.text, got.err, status)
	}
}

// over waits until Run has returned, and returns its error and how long the end took.
func (s *shop) over() (error, time.Duration) {
	s.t.Helper()
	select {
	case err := <-s.result:
		return err, s.ended.Sub(s.stopped)
	case <-time.After(10 * time.Minute):
		s.t.Fatal("ten minutes after the signal, Run had not returned")
		return nil, 0
	}
}

func (s *shop) at(d time.Duration) { time.Sleep(d - time.Since(s.stopped)) }

func (s *shop) shirts() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Join(s.printed, ", ")
}

func TestQuietEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := open(t)
		defer s.close()
		s.expect("/readyz while the shop is open", s.ask("GET", "/readyz"), 200)
		s.stop()
		synctest.Wait()
		s.expect("/readyz right after the signal", s.ask("GET", "/readyz"), 503)
		s.expect("an order right after the signal", s.ask("POST", "/orders/red"), 200)
		s.at(notice - blink)
		s.expect("/readyz at the end of Notice", s.ask("GET", "/readyz"), 503)
		s.expect("an order at the end of Notice", s.ask("POST", "/orders/blue"), 200)
		s.at(notice + blink)
		if got := s.ask("POST", "/orders/green"); got.err == nil {
			t.Errorf("an order after Notice got the status %d, want no connection", got.status)
		}
		err, took := s.over()
		if err != nil || took > notice+time.Second {
			t.Errorf("nobody had anything left to do, and Run returned %v after %v, want nil soon after Notice (%v)", err, took, notice)
		}
		if got := s.shirts(); got != "red printed, blue printed" {
			t.Errorf("the jobs: %q, want red and blue printed", got)
		}
	})
}

// A slow request ends long after Notice and adds a job then.
func TestLastRequestAddsAJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := open(t)
		defer s.close()
		before := s.later("POST", "/orders/red?takes=10s&prints=4s")
		s.stop()
		s.at(notice - time.Second)
		during := s.later("POST", "/orders/blue?takes=8s&prints=1s")
		err, took := s.over()
		s.expect("an order from before the signal", <-before, 200)
		s.expect("an order from the time of Notice", <-during, 200)
		if got := s.shirts(); got != "blue printed, red printed" && got != "red printed, blue printed" {
			t.Errorf("Run has returned, and the jobs are %q, want both shirts printed", got)
		}
		if want := 14 * time.Second; err != nil || took < want || took > want+time.Second {
			t.Errorf("the last job was done %v after the signal, and Run returned %v after %v, want nil at that time", want, err, took)
		}
	})
}

func TestLimit(t *testing.T) {
	for _, tt := range []struct {
		name   string
		orders []string
		shirts string
	}{
		{"a job that takes too long", []string{"/orders/red?prints=1h"}, "red given up"},
		{"a request that takes too long", []string{"/orders/red?takes=1h"}, ""},
		{"a job and a request that take too long", []string{"/orders/red?prints=1h", "/orders/blue?takes=1h"}, "red given up"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s := open(t)
				defer s.close()
				var customers []<-chan answer
				for _, order := range tt.orders {
					customers = append(customers, s.later("POST", order))
				}
				s.stop()
				err, took := s.over()
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("Run returned %v, want an error wrapping context.DeadlineExceeded", err)
				}
				if took < limit || took > limit+time.Second {
					t.Errorf("Run returned %v after the signal, want it at Limit (%v), which includes Notice", took, limit)
				}
				time.Sleep(blink)
				if shirts := s.shirts(); shirts != tt.shirts {
					t.Errorf("after Limit the jobs are %q, want %q", shirts, tt.shirts)
				}
				for i, got := range customers {
					select {
					case <-got:
					default:
						t.Errorf("Run has returned, and the connection of %s is still open", tt.orders[i])
					}
				}
			})
		})
	}
}

func TestCannotServe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := open(t)
		defer s.close()
		s.net.Close()
		select {
		case err := <-s.result:
			if !errors.Is(err, net.ErrClosed) {
				t.Errorf("the listener was broken, and Run returned %v, want its error", err)
			}
		case <-time.After(time.Minute):
			t.Error("the listener was broken, and Run still waited a minute later")
		}
	})
}
