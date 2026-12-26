package worker

import (
	"context"
	"testing"
	"time"
)

func TestWorkerHandlesJobs(t *testing.T) {
	ctx := context.Background()

	jobs := make(chan string)
	handled := make(chan string, 2)
	done := Start(ctx, jobs, func(job string) { handled <- job })
	t.Cleanup(func() {
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("the worker was still running after the test ended: its context was never cancelled")
		}
	})

	jobs <- "resize photo-1.jpg"
	jobs <- "resize photo-2.jpg"
	for _, want := range []string{"resize photo-1.jpg", "resize photo-2.jpg"} {
		if got := <-handled; got != want {
			t.Errorf("handled %q, want %q", got, want)
		}
	}
}
