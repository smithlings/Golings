// I AM NOT DONE

// Thumbnails runs a batch of image jobs on a small pool of workers. Each
// worker opens its job's file and sends a Result back on a channel, and Run
// collects the results, writes the failures to the log, and returns them.
//
// The batch works, but the log is noisy: an idea from an earlier chapter is
// wrong somewhere in this code.
//
// Done when:
//
//   - Run, a method of Processor that takes a slice of Job, returns nil when
//     every job succeeds.
//   - Otherwise its error wraps the cause of each failed job, in job order,
//     each starting with "job N: ".
//   - Each failed job is logged exactly once, at error level.
//   - A successful job is not logged.
package thumbnails

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"
)

type Job struct {
	ID   int
	Path string
}

type result struct {
	index int
	err   error
}

type Processor struct {
	Log  *slog.Logger
	Open func(path string) error
}

func (p *Processor) process(j Job) error {
	if err := p.Open(j.Path); err != nil {
		p.Log.Error("open failed", "job", j.ID, "path", j.Path, "err", err)
		return fmt.Errorf("job %d: open %s: %w", j.ID, j.Path, err)
	}
	return nil
}

// Run processes jobs on the given number of workers.
func (p *Processor) Run(jobs []Job, workers int) error {
	todo := make(chan int)
	results := make(chan result)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range todo {
				results <- result{i, p.process(jobs[i])}
			}
		})
	}
	go func() {
		for i := range jobs {
			todo <- i
		}
		close(todo)
		wg.Wait()
		close(results)
	}()

	errs := make([]error, len(jobs))
	for r := range results {
		if r.err != nil {
			p.Log.Error("job failed", "err", r.err)
		}
		errs[r.index] = r.err
	}
	return errors.Join(errs...)
}
