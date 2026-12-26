// Wrong: closes the jobs before the requests, so the last orders are turned away.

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
	late := jobs.Close(end)
	err := srv.Shutdown(end)
	if err != nil {
		srv.Close() // Shutdown leaves busy connections open
	}
	return errors.Join(err, late)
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
