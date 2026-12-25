// Wrong: tells the worker to stop but never finds out whether it did.

package worker

import "testing"

func TestWorkerHandlesJobs(t *testing.T) {
	jobs := make(chan string)
	handled := make(chan string, 2)
	Start(t.Context(), jobs, func(job string) { handled <- job })

	jobs <- "resize photo-1.jpg"
	jobs <- "resize photo-2.jpg"
	for _, want := range []string{"resize photo-1.jpg", "resize photo-2.jpg"} {
		if got := <-handled; got != want {
			t.Errorf("handled %q, want %q", got, want)
		}
	}
}
