//go:build !racebug

package racewitness

// This file grades your test. You can read it, but don't edit it.

import (
	"os/exec"
	"strings"
	"testing"
)

func raceTest(t *testing.T, tags string) (string, bool) {
	t.Helper()
	args := []string{"test", "-race", "-count=1", "-run", "^TestConcurrentTouch$"}
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	out, err := exec.CommandContext(t.Context(), "go", append(args, ".")...).CombinedOutput()
	return string(out), err != nil
}

func TestCheckCatchesTheRace(t *testing.T) {
	out, failed := raceTest(t, "racebug")
	if !failed {
		t.Error("TestConcurrentTouch passes on session_racebug.go. Touch and Get must run in different goroutines at the same time, and the test must wait for them before it returns")
		return
	}
	if !strings.Contains(out, "DATA RACE") && !strings.Contains(out, "concurrent map") {
		t.Errorf("TestConcurrentTouch fails on session_racebug.go, but not because of the race:\n%s", out)
	}
}

func TestCheckPassesOnTheFix(t *testing.T) {
	if out, failed := raceTest(t, ""); failed {
		t.Errorf("TestConcurrentTouch fails on session.go, which has no race:\n%s", out)
	}
}
