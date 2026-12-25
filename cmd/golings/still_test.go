package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const stillRunning = "Still building and testing. The first run can take a few minutes.\n"

func TestSayStillRunning(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  time.Duration
		want string
	}{
		{"quick", quietFor - time.Millisecond, ""},
		{"slow", quietFor + time.Millisecond, stillRunning},
		{"very slow", time.Hour, stillRunning},
	} {
		synctest.Test(t, func(t *testing.T) {
			var out bytes.Buffer
			stop := sayStillRunning(&out, quietFor)
			time.Sleep(tc.run)
			stop()
			time.Sleep(time.Hour)
			if out.String() != tc.want {
				t.Errorf("a %s run printed %q, want %q", tc.name, out.String(), tc.want)
			}
		})
	}
}

// Each command that runs tests prints the line once, however many exercises it checks.
func TestStillRunningOnce(t *testing.T) {
	soundModule(t, nil)
	before, stderr := quietFor, os.Stderr
	t.Cleanup(func() { quietFor, os.Stderr = before, stderr })
	quietFor = 0
	for _, tc := range []struct {
		name string
		run  func() error
		want int
	}{
		{"run", func() error { return runOne(t.Context(), "01_x/02_z") }, 1},
		{"verify", func() error { return verify(t.Context(), "exercises", "01_x") }, 1},
		{"list", func() error { return list(t.Context()) }, 1},
	} {
		path := filepath.Join(t.TempDir(), "stderr")
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		os.Stderr = file
		tc.run() // the exercise may fail. Only the line counts here.
		os.Stderr = stderr
		file.Close()
		if n := strings.Count(readText(path), stillRunning); n != tc.want {
			t.Errorf("%s printed the line %d times, want %d", tc.name, n, tc.want)
		}
	}
}
