package session

// This file grades your tests. You can read it, but don't edit it.

import (
	"os/exec"
	"strings"
	"testing"
)

func TestCheckExpiryIsFast(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-timeout", "1s", "-run", "^TestExpiry$", ".")
	out, err := cmd.CombinedOutput()
	switch {
	case strings.Contains(string(out), "test timed out"):
		t.Error("TestExpiry takes longer than 1s, want it to finish at once: its sleeps wait on the real clock")
	case err != nil:
		t.Errorf("TestExpiry failed:\n%s", out)
	}
}
