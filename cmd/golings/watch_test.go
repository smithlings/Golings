package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// predictRepo has one exercise with a PREDICT.md that is answered.
func predictRepo(t *testing.T, code string) (dir string) {
	t.Helper()
	const doc = "# P\n\n## How many?\n\n%\n\n## Ready? Write yes below once your answers are final.\n\nyes\n"
	soundModule(t, nil)
	if err := os.RemoveAll("exercises"); err != nil {
		t.Fatal(err)
	}
	dir = filepath.Join("exercises", "01_x", "01_y")
	write(t, ".", map[string]string{
		"exercises/01_x/01_y/PREDICT.md": strings.Replace(doc, "%", "two", 1),
		"solutions/01_x/01_y/PREDICT.md": strings.Replace(doc, "%", "three, because of the zero", 1),
		"exercises/01_x/01_y/y.go":       code,
		"exercises/01_x/01_y/y_test.go":  "package y\n\nimport \"testing\"\n\nfunc TestY(t *testing.T) {\n\tif N != 3 {\n\t\tt.Error(N)\n\t}\n}\n",
	})
	return dir
}

// typing stands in for the keyboard and returns what the learner types into.
func typing(t *testing.T) (keys io.WriteCloser) {
	t.Helper()
	in, keys := io.Pipe()
	old := keyboard
	keyboard = func() *walk { return newLiveWalk(in, os.Stdout) }
	t.Cleanup(func() { keyboard = old; keys.Close() })
	return keys
}

// watching runs watch and returns what it prints, as it comes.
func watching(t *testing.T, ctx context.Context) (screen func(want string), end func() string) {
	t.Helper()
	return watchingArgs(t, ctx)
}

func watchingArgs(t *testing.T, ctx context.Context, args ...string) (screen func(want string), end func() string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "screen")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = file
	done := make(chan error, 1)
	go func() { done <- watchArgs(ctx, args) }()
	return func(want string) {
			t.Helper()
			for range 3000 {
				if strings.Contains(readText(path), want) {
					return
				}
				time.Sleep(20 * time.Millisecond)
			}
			t.Fatalf("%q never came:\n%s", want, readText(path))
		}, func() string {
			t.Helper()
			select {
			case err := <-done:
				if err != nil {
					t.Error(err)
				}
			case <-time.After(20 * time.Second):
				t.Fatalf("watch goes on:\n%s", readText(path))
			}
			os.Stdout = old
			file.Close()
			return readText(path)
		}
}

const solvedY = "package y\n\nconst N = 3\n"

// The learner repairs the code and deletes the marker in one save.
func TestWatchShowsOurAnswersBeforeItGoesOn(t *testing.T) {
	dir := predictRepo(t, "// I AM NOT DONE\n\npackage y\n\nconst N = 2\n")
	keys := typing(t)
	screen, end := watching(t, t.Context())
	screen("Watching for changes. Ctrl+C to quit.")
	io.WriteString(keys, "\n\n") // an Enter that nobody asked for
	write(t, dir, map[string]string{"y.go": solvedY})
	screen("Press Enter for the next exercise")
	time.Sleep(200 * time.Millisecond)
	if got := readText(screenFile(t)); strings.Contains(got, "Every exercise is done.") {
		t.Errorf("watch went on before anybody could read:\n%s", got)
	}
	io.WriteString(keys, "\n")
	if got := end(); !strings.Contains(got, "three, because of the zero") || !strings.Contains(got, "Every exercise is done.") {
		t.Errorf("watch:\n%s", got)
	}

	// The next day nobody has to press Enter for it again.
	_, end = watching(t, t.Context())
	if got := end(); strings.Contains(got, "Press Enter") {
		t.Errorf("watch asks again:\n%s", got)
	}
}

func screenFile(t *testing.T) string { t.Helper(); return os.Stdout.Name() }

func TestWatchWaitsOnlyForNews(t *testing.T) {
	for _, tt := range []struct {
		name  string
		shown map[string]string // in .golings
		code  string
		asks  bool
	}{
		{"repaired while watch was not running", map[string]string{"shown/01_x/00_before": ""}, solvedY, true},
		{"seen in run or watch", map[string]string{"shown/01_x/01_y": ""}, solvedY, false},
		{"done before the runner kept notes", map[string]string{"predictions/01_x/01_y.md": "x"}, solvedY, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			predictRepo(t, tt.code)
			write(t, state, tt.shown)
			keys := typing(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			screen, end := watching(t, ctx)
			if tt.asks {
				screen("Press Enter")
				io.WriteString(keys, "\n")
			}
			if got := end(); strings.Contains(got, "Press Enter") != tt.asks {
				t.Errorf("asks %v, want %v:\n%s", !tt.asks, tt.asks, got)
			}
		})
	}
}

// manySolved has two solved exercises and an open one, and a learner who solved
// them before the runner kept notes.
func manySolved(t *testing.T) {
	t.Helper()
	predictRepo(t, solvedY)
	write(t, ".", map[string]string{
		"exercises/01_x/02_z/PREDICT.md":   readText("exercises/01_x/01_y/PREDICT.md"),
		"exercises/01_x/02_z/y.go":         solvedY,
		"exercises/01_x/02_z/y_test.go":    readText("exercises/01_x/01_y/y_test.go"),
		"exercises/01_x/03_open/y.go":      "// I AM NOT DONE\n\npackage y\n",
		"exercises/01_x/03_open/y_test.go": "package y\n",
	})
}

// A learner who is far along uses run, or stops watch early, before watch has come
// to the open exercise for the first time.
func TestWatchDoesNotAskAboutOldExercises(t *testing.T) {
	for _, tt := range []struct {
		name   string
		before func(t *testing.T)
	}{
		{"after run", func(t *testing.T) {
			printed(t, func() {
				if err := runOne(t.Context(), "01_x/02_z"); err != nil {
					t.Error(err)
				}
			})
		}},
		{"after a watch that was stopped early", func(t *testing.T) {
			// The open exercise is not there yet, so this watch sees only old ones.
			if err := os.Rename("exercises/01_x/03_open", "later"); err != nil {
				t.Fatal(err)
			}
			_, end := watching(t, t.Context())
			end()
			// It had come only to the first one.
			os.Remove(filepath.Join(state, "shown", "01_x", "02_z"))
			if err := os.Rename("later", "exercises/01_x/03_open"); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			manySolved(t)
			keys := typing(t)
			go func() { // so that a watch that asks goes on
				for t.Context().Err() == nil {
					if _, err := io.WriteString(keys, "\n"); err != nil {
						return
					}
					time.Sleep(100 * time.Millisecond)
				}
			}()
			tt.before(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			screen, end := watching(t, ctx)
			screen("Watching for changes")
			cancel()
			if got := end(); strings.Contains(got, "Press Enter") {
				t.Errorf("watch asks about exercises that were solved long ago:\n%s", got)
			}
		})
	}
}

// First the learner sees PASS with our answers, and then deletes the marker.
func TestWatchDoesNotShowTheSameTwice(t *testing.T) {
	dir := predictRepo(t, "// I AM NOT DONE\n\n"+solvedY)
	typing(t)
	screen, end := watching(t, t.Context())
	screen("Watching for changes")
	write(t, dir, map[string]string{"y.go": solvedY})
	if got := end(); strings.Contains(got, "Press Enter") || !strings.Contains(got, "three, because") {
		t.Errorf("watch:\n%s", got)
	}
}

// A learner leaves an exercise open and goes on with a later chapter.
func TestWatchFrom(t *testing.T) {
	predictRepo(t, marker+"\n\n"+solvedY)
	write(t, ".", map[string]string{
		"exercises/02_z/01_a/y.go":      marker + "\n\n" + solvedY,
		"exercises/02_z/01_a/y_test.go": "package y\n",
	})
	typing(t)
	screen, end := watchingArgs(t, t.Context(), "02_z")
	screen("[2/2]  " + filepath.FromSlash("exercises/02_z/01_a"))
	screen("Watching for changes")
	write(t, "exercises/02_z/01_a", map[string]string{"y.go": solvedY})
	got := end()
	if strings.Contains(got, "01_x/01_y") || strings.Contains(got, "Every exercise is done.") || !strings.Contains(got, "Every exercise from 02_z/01_a on is done.") {
		t.Errorf("watch 02_z:\n%s", got)
	}
	if err := watchArgs(t.Context(), []string{"nothing"}); err == nil || !strings.Contains(err.Error(), "no exercise is called") {
		t.Errorf("watch nothing: %v", err)
	}
}

func TestCtrlCAtPressEnter(t *testing.T) {
	predictRepo(t, solvedY)
	write(t, state, map[string]string{"shown/x": ""})
	typing(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	screen, end := watching(t, ctx)
	screen("Press Enter for the next exercise, or Ctrl+C to quit.")
	cancel()
	if got := end(); strings.Contains(got, "Every exercise is done.") {
		t.Errorf("Ctrl+C counts as Enter:\n%s", got)
	}
}

func TestExplains(t *testing.T) {
	t.Chdir(t.TempDir())
	write(t, ".", map[string]string{"solutions/01_x/02_z/RECALL.md": "an idea"})
	for _, tt := range []struct {
		name string
		r    result
		want bool
	}{
		{"nothing but DONE", result{dir: "exercises/01_x/01_y"}, false},
		{"PREDICT", result{dir: "exercises/01_x/01_y", prediction: "two"}, true},
		{"stages", result{dir: "exercises/01_x/01_y", cost: []string{"stage 1"}}, true},
		{"recall", result{dir: "exercises/01_x/02_z"}, true},
		{"triage", result{dir: "exercises/01_x/01_y", doc: &docResult{}}, true},
	} {
		if got := tt.r.explains(); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestListStopped(t *testing.T) {
	predictRepo(t, solvedY)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var err error
	out := printed(t, func() { err = list(ctx) })
	if err == nil || !strings.Contains(err.Error(), "1 of 1 exercises were not tested") || strings.Contains(out, "todo") || strings.Contains(out, "done") {
		t.Errorf("list after Ctrl+C: %v\n%s", err, out)
	}
	if out := printed(t, func() { err = verify(ctx, "exercises", "") }); err == nil || strings.Contains(out, "FAIL") {
		t.Errorf("verify after Ctrl+C: %v\n%s", err, out)
	}
	if out := printed(t, func() { err = list(t.Context()) }); err != nil || !strings.Contains(out, "1/1 done") {
		t.Errorf("list: %v\n%s", err, out)
	}
}

func TestStoppedAfter(t *testing.T) {
	if err := stoppedAfter([]result{{}, {passed: true}}); err != nil {
		t.Error(err)
	}
	if err := stoppedAfter([]result{{passed: true}, {stopped: true}}); err == nil || !strings.Contains(err.Error(), "1 of 2") {
		t.Error(err)
	}
}

func TestShowProgress(t *testing.T) {
	var out bytes.Buffer
	checked, stop := showProgress(&out, 2, true)
	checked()
	checked()
	stop()
	if got, want := out.String(), "Tested 0 of 2\rTested 1 of 2\rTested 2 of 2\r\033[K"; got != want {
		t.Errorf("in a terminal %q, want %q", got, want)
	}
	out.Reset()
	checked, stop = showProgress(&out, 2, false)
	checked()
	stop()
	if out.Len() > 0 {
		t.Errorf("in a file %q, want nothing", out.String())
	}
}

func TestLiveWalk(t *testing.T) {
	in, keys := io.Pipe()
	w := newLiveWalk(in, io.Discard)
	io.WriteString(keys, "old\n")
	time.Sleep(50 * time.Millisecond) // the listener drops it
	go func() {
		time.Sleep(50 * time.Millisecond)
		io.WriteString(keys, "new\n")
	}()
	if got, err := w.ask(t.Context(), "?"); got != "new" || err != nil {
		t.Errorf("ask = %q, %v, want what was typed after the question", got, err)
	}
	keys.Close()
	for range 2 {
		if _, err := w.ask(t.Context(), "?"); !errors.Is(err, errNoAnswer) {
			t.Errorf("after the end: %v, want errNoAnswer", err)
		}
	}
}

func TestTimeoutReport(t *testing.T) {
	const trace = "panic: test timed out after 1m0s\n\trunning tests:\n\t\tTestSum (59s)\n\ngoroutine 9 [running]:\ntesting.(*M).startAlarm.func1()\n\t/go/src/testing/testing.go:2961 +0x605\n\ngoroutine 7 [chan receive]:\nx.Sum()\n\t/home/ida/golings/exercises/03_loops/01_sum/sum_test.go:4 +0x1\n\t/home/ida/golings/exercises/03_loops/01_sum/sum.go:12 +0x605\nFAIL\tx\t60.1s\nFAIL\n"
	got := timeoutReport("--- FAIL: TestOne (0.00s)\n    sum_test.go:3: got 1\n"+trace, "exercises/03_loops/01_sum")
	for _, want := range []string{"sum_test.go:3: got 1", "running: TestSum.", "Your code was at exercises/03_loops/01_sum/sum.go:12.", "a loop that never ends"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing in\n%s", want, got)
		}
	}
	if strings.Contains(got, "goroutine 9") || !strings.HasSuffix(got, "for example to 5m.") {
		t.Errorf("the trace is there, or the explanation is not last:\n%s", got)
	}
	const killed = "SIGQUIT: quit\nPC=0x6158b8 m=0\n\ngoroutine 1 [running]:\nmain.main()\n\t/x.go:1\nrip    0x6158b8\n*** Test killed with quit: ran too long (1m3s).\nFAIL\tx\t63.1s\n"
	if got := timeoutReport(killed, "exercises/x"); !stoppedByGo.MatchString(killed) || strings.Contains(got, "rip") {
		t.Errorf("a loop in init:\n%s", got)
	}
	if got := timeoutReport("panic: test timed out after 1m0s\n", "exercises/x"); !strings.HasPrefix(got, "The tests did not finish within") {
		t.Errorf("without a trace:\n%s", got)
	}
}
