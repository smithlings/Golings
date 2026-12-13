package topwords

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

// loaders returns one loader per document. Each loader blocks until every
// loader has started, which only happens when they run concurrently.
func loaders(docs []string, sequential *atomic.Bool) []func() string {
	var started atomic.Int32
	allStarted := make(chan struct{})
	out := make([]func() string, len(docs))
	for i, doc := range docs {
		out[i] = func() string {
			if int(started.Add(1)) == len(docs) {
				close(allStarted)
			}
			select {
			case <-allStarted:
			case <-time.After(2 * time.Second):
				sequential.Store(true)
			}
			return doc
		}
	}
	return out
}

func TestTopWords(t *testing.T) {
	docs := []string{
		"Go is fast and Go is simple",
		"simple tools make fast teams",
		"go build and go test",
	}
	var sequential atomic.Bool
	got := TopWords(loaders(docs, &sequential), 4)
	if sequential.Load() {
		t.Fatal("the loaders ran one at a time: start each in its own goroutine")
	}
	want := []WordCount{{"go", 4}, {"and", 2}, {"fast", 2}, {"is", 2}}
	if !slices.Equal(got, want) {
		t.Errorf("TopWords(..., 4) =\n  %v\nwant\n  %v", got, want)
	}
}

func TestTopWordsFewerThanN(t *testing.T) {
	var sequential atomic.Bool
	got := TopWords(loaders([]string{"ok ok"}, &sequential), 10)
	if want := []WordCount{{"ok", 2}}; !slices.Equal(got, want) {
		t.Errorf("TopWords with one word = %v, want %v", got, want)
	}
}
