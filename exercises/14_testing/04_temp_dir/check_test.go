package report

// This file grades your tests. You can read it, but don't edit it.

import (
	"os"
	"os/exec"
	"testing"
)

func TestCheckNothingLeftBehind(t *testing.T) {
	tmp := t.TempDir()
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-run", "^TestWrite$", ".")
	cmd.Env = append(os.Environ(), "TMPDIR="+tmp, "GOTMPDIR="+t.TempDir())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("TestWrite failed:\n%s", out)
	}
	entries, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Errorf("TestWrite left %s behind in the temp directory: let the test clean up after itself", e.Name())
	}
}
