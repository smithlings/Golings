package mixedracestats

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Result is the outcome of one probe of one host.
type Result struct {
	Host    string
	Round   int
	Latency time.Duration // how long the host took to answer; 0 on failure
	Err     error
}

// Up reports whether the host answered.
func (r Result) Up() bool { return r.Err == nil }

// ProbeFunc checks one host and returns how long it took to answer. It
// must give up when ctx is done.
type ProbeFunc func(ctx context.Context, host string) (time.Duration, error)

// ErrTimeout marks a probe that did not answer within Pool.Timeout.
var ErrTimeout = errors.New("probe timed out")

// Pool probes hosts with a fixed number of workers, so a fleet of
// thousands does not open thousands of connections at once.
type Pool struct {
	Workers int           // probes in flight at once; 0 means 4
	Timeout time.Duration // per probe; 0 means 2s
	Probe   ProbeFunc
}

// Check probes every host once. Results arrive on the returned channel in
// the order the probes finish, and the channel is closed after the last
// one. The caller must drain the channel. If ctx is cancelled, hosts not
// yet started are skipped.
func (p *Pool) Check(ctx context.Context, round int, hosts []string) <-chan Result {
	workers := p.Workers
	if workers <= 0 {
		workers = 4
	}
	workers = max(min(workers, len(hosts)), 1)

	jobs := make(chan string)
	out := make(chan Result, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for host := range jobs {
				out <- p.probe(ctx, round, host)
			}
		})
	}
	go func() {
		defer close(jobs)
		for _, host := range hosts {
			select {
			case jobs <- host:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// probe runs one probe under the pool's timeout and labels its error.
func (p *Pool) probe(ctx context.Context, round int, host string) Result {
	timeout := p.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	r := Result{Host: host, Round: round}
	d, err := p.Probe(ctx, host)
	switch {
	case err == nil:
		r.Latency = d
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		r.Err = fmt.Errorf("probe %s: %w after %v: %w", host, ErrTimeout, timeout, err)
	default:
		r.Err = fmt.Errorf("probe %s: %w", host, err)
	}
	return r
}
