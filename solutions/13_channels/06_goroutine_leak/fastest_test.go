package goroutineleak

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

var (
	errNotFound = errors.New("file not found")
	errRefused  = errors.New("connection refused")
)

// fakeMirror is a server that answers after some time, with an error or a file.
type fakeMirror struct {
	after time.Duration
	err   error
}

// runFastest calls Fastest and then looks at what is still running.
func runFastest(t *testing.T, mirrors map[string]fakeMirror) (string, error) {
	t.Helper()
	var names []string
	for name := range mirrors {
		names = append(names, name)
	}
	var running atomic.Int64
	got, err := Fastest(t.Context(), names, func(ctx context.Context, name string) (string, error) {
		running.Add(1)
		defer running.Add(-1)
		select {
		case <-time.After(mirrors[name].after):
			return "file from " + name, mirrors[name].err
		case <-ctx.Done():
			return "", ctx.Err()
		}
	})
	synctest.Wait()
	if n := running.Load(); n > 0 {
		t.Errorf("%d downloads are still running after Fastest returned. Nobody wants their file any more, so cancel their ctx", n)
	}
	time.Sleep(time.Hour) // now every download has ended, cancelled or not
	synctest.Wait()
	buf := make([]byte, 1<<16)
	if n := strings.Count(string(buf[:runtime.Stack(buf, true)]), ".Fastest.func"); n > 0 {
		t.Errorf("%d goroutines from Fastest are still blocked an hour after it returned, each waiting to send its reply", n)
	}
	return got, err
}

func TestFailureDoesNotWin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got, err := runFastest(t, map[string]fakeMirror{
			"eu": {after: 80 * time.Millisecond},
			"us": {after: 20 * time.Millisecond, err: errNotFound},
			"ap": {after: 30 * time.Second},
		})
		if got != "file from eu" || err != nil {
			t.Errorf("Fastest = %q, %v; want %q, nil: us was the quickest, but it has no file", got, err, "file from eu")
		}
	})
}

func TestQuickestWins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got, err := runFastest(t, map[string]fakeMirror{
			"eu": {after: 80 * time.Millisecond},
			"us": {after: 20 * time.Millisecond},
			"ap": {after: 30 * time.Second},
		})
		if got != "file from us" || err != nil {
			t.Errorf("Fastest = %q, %v; want the quickest mirror: %q, nil", got, err, "file from us")
		}
	})
}

func TestEveryMirrorFails(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, err := runFastest(t, map[string]fakeMirror{
			"eu": {after: 80 * time.Millisecond, err: errRefused},
			"us": {after: 20 * time.Millisecond, err: errNotFound},
		})
		for _, want := range []error{errRefused, errNotFound} {
			if !errors.Is(err, want) {
				t.Errorf("Fastest error = %v, want one that wraps %q: say why each mirror failed", err, want)
			}
		}
	})
}

func TestNoMirrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan error, 1)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go func() {
			_, err := Fastest(ctx, nil, nil)
			done <- err
		}()
		select {
		case err := <-done:
			if err == nil {
				t.Error("Fastest without mirrors returned no error, and there is no file either")
			}
		case <-time.After(time.Hour):
			t.Fatal("Fastest without mirrors waits for a reply that nobody will send")
		}
	})
}

func TestCallerCancels(t *testing.T) {
	for range 20 { // which case of a select wins is random, so once is not enough
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			time.AfterFunc(time.Second, cancel)
			done := make(chan error, 1)
			go func() {
				_, err := Fastest(ctx, []string{"eu", "us", "ap"}, func(ctx context.Context, _ string) (string, error) {
					<-ctx.Done()
					return "", ctx.Err()
				})
				done <- err
			}()
			select {
			case err := <-done:
				if err == nil {
					t.Fatal("Fastest returned no error after the caller cancelled ctx, and there is no file either")
				}
			case <-time.After(time.Hour):
				t.Fatal("the caller cancelled ctx an hour ago, and Fastest still waits: count the replies that it expects and the ones that were sent")
			}
		})
	}
}
