// A shop prints T-shirts to order. POST /orders answers at once, and the printing goes on as a job in the background. A new
// version comes out every day. For that, the manager starts new copies of the program and stops the old ones with SIGTERM. Each
// time a few customers see an error, and now and then a paid shirt is never printed.
//
// 18_http_server/06_graceful_shutdown and 29_on_your_own/02_ready_to_run were about finishing the requests that run. Two
// things are new. The manager needs a few seconds until it no longer sends requests here, so for a moment requests
// still come in after the signal. And there is work that no request waits for. The README of the pack has a section "The end of
// a program" (extras/deploy/README.md).
//
// In main, ctx comes from signal.NotifyContext(context.Background(), syscall.SIGTERM). The type Jobs below is finished.
//
// Ask yourself: Who can still give the program work at each moment, and what has to be closed last?
//
// Done when: Run serves the shop and GET /readyz on ln until ctx ends. The jobs are Jobs from NewJobs, and Timing holds
// Notice and Limit. When ctx ends, this happens, counted from that moment:
//
//   - At once, GET /readyz answers 503. Before, it was 200.
//   - For the time Notice, everything else goes on, also for new connections.
//   - Then Run takes no new connections. The requests that run are finished, and a job that they add is accepted and done.
//   - When the last request and the last job are done, Run returns nil. It does not wait longer than that.
//   - After the time Limit, which includes Notice, the end comes in any case: the ctx of the jobs that still run
//     ends, open connections are closed, and Run returns an error that wraps context.DeadlineExceeded.
//   - If the server cannot serve, Run returns that error at once, without waiting for ctx. After ctx has ended, nobody
//     looks for such an error any more.
package lastorders

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

// Timing says how long the end may take. The manager kills the program some seconds after Limit.
type Timing struct {
	Notice time.Duration // how long the manager may still send requests
	Limit  time.Duration // when all has to be over
}

// Run serves the shop until ctx ends, and then brings all work to an end.
func Run(ctx context.Context, ln net.Listener, shop http.Handler, jobs *Jobs, t Timing) error {
	mux := http.NewServeMux()
	mux.Handle("/", shop)
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if ctx.Err() != nil {
			http.Error(w, "stopping", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, "ready")
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(ln) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	// Notice, the requests and the jobs share this time.
	end, cancel := context.WithTimeout(context.Background(), t.Limit)
	defer cancel()

	// The manager needs a moment until it sends nobody here any more.
	select {
	case <-time.After(t.Notice):
	case <-end.Done():
	}

	// First the requests, because they can still add jobs.
	err := srv.Shutdown(end)
	if err != nil {
		srv.Close() // Shutdown leaves busy connections open
	}
	return errors.Join(err, jobs.Close(end))
}

// Jobs runs work in the background.
type Jobs struct {
	mu     sync.Mutex
	closed bool
	wg     sync.WaitGroup
	ctx    context.Context
	cancel context.CancelFunc
}

// NewJobs returns Jobs that accept work.
func NewJobs() *Jobs {
	ctx, cancel := context.WithCancel(context.Background())
	return &Jobs{ctx: ctx, cancel: cancel}
}

// Add starts a job and returns true. After Close it returns false, and the job never runs. The ctx of
// the job ends only when Close loses its patience.
func (j *Jobs) Add(job func(ctx context.Context)) bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.closed {
		return false
	}
	j.wg.Go(func() { job(j.ctx) })
	return true
}

// Close accepts no new jobs and waits for those that run. When ctx ends first, it ends the ctx of
// the jobs and returns ctx.Err() without waiting any longer.
func (j *Jobs) Close(ctx context.Context) error {
	j.mu.Lock()
	j.closed = true
	j.mu.Unlock()
	defer j.cancel()
	done := make(chan struct{})
	go func() { j.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
