//go:build !racebug

package racewitness

// This file grades your test. You can read it, but don't edit it.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func raceTest(t *testing.T, flags ...string) (string, bool) {
	t.Helper()
	args := append([]string{"test", "-race", "-count=1", "-run", "^TestConcurrentTouch$"}, flags...)
	out, err := exec.CommandContext(t.Context(), "go", append(args, ".")...).CombinedOutput()
	return string(out), err != nil
}

func TestCheckCatchesTheRace(t *testing.T) {
	out, failed := raceTest(t, "-tags", "racebug")
	if !failed {
		t.Error("TestConcurrentTouch passes on session_racebug.go. want it to fail under the race detector. The detector reports only accesses that really happen during the run")
		return
	}
	if !strings.Contains(out, "DATA RACE") && !strings.Contains(out, "concurrent map") {
		t.Errorf("TestConcurrentTouch fails on session_racebug.go, but not because of the race:\n%s", out)
	}
}

func TestCheckPassesOnTheFix(t *testing.T) {
	if out, failed := raceTest(t); failed {
		t.Errorf("TestConcurrentTouch fails on session.go, which has no race:\n%s", out)
	}
}

// slowed is added to a copy of session.go in which each call begins with pause. A
// goroutine that nobody waits for is then still running when the test is over.
const slowed = `
var calls atomic.Int32

func pause() {
	if calls.Add(1) <= 20 {
		time.Sleep(200 * time.Millisecond)
	}
}
`

const slowedTest = `package racewitness

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	code := m.Run()
	time.Sleep(20 * time.Millisecond) // some may be about to return
	buf := make([]byte, 1<<20)
	if strings.Contains(string(buf[:runtime.Stack(buf, true)]), ".TestConcurrentTouch") {
		fmt.Println("STILL RUNNING")
		code = 1
	}
	os.Exit(code)
}
`

func TestCheckWaitsForItsGoroutines(t *testing.T) {
	src, err := os.ReadFile("session.go")
	if err != nil {
		t.Fatal(err)
	}
	code := strings.Replace(string(src), "\t\"sync\"\n", "\t\"sync\"\n\t\"sync/atomic\"\n", 1)
	code = strings.ReplaceAll(code, "\ts.mu.Lock()\n", "\tpause()\n\ts.mu.Lock()\n") + slowed

	// -overlay builds the package as if these files stood in this folder.
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	replace := make(map[string]string)
	for name, text := range map[string]string{"session.go": code, "slowed_test.go": slowedTest} {
		tmp := filepath.Join(dir, name)
		if err := os.WriteFile(tmp, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		replace[filepath.Join(here, name)] = tmp
	}
	overlay, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(file, overlay, 0o600); err != nil {
		t.Fatal(err)
	}
	if out, _ := raceTest(t, "-overlay", file); strings.Contains(out, "STILL RUNNING") {
		t.Error("TestConcurrentTouch returns while goroutines it started are still running. The detector sees nothing that happens after the test, so such a test can miss the race")
	}
}
