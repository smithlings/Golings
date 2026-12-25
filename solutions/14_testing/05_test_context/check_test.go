package worker

// This file grades your tests. You can read it, but don't edit it.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckCatchesMutants(t *testing.T) {
	for _, m := range []struct{ from, to, message string }{
		{"handle(job)", "handle(job + \"!\")",
			"passes on a worker that hands over the wrong job, want it to check what was handled"},
		{"case <-ctx.Done():\n\t\t\t\treturn\n", "",
			"passes on a worker that ignores its context, want a Cleanup that waits until the worker has stopped"},
	} {
		if !mutantFails(t, "^TestWorkerHandlesJobs$", "worker.go", m.from, m.to) {
			t.Errorf("TestWorkerHandlesJobs %s", m.message)
		}
	}
}

// mutantFails runs the tests that match run against a broken copy of file, in
// which the code from is replaced with to, and reports whether they failed.
func mutantFails(t *testing.T, run, file, from, to string) bool {
	t.Helper()
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(src), from) != 1 {
		t.Fatalf("%s does not contain %q once. Put its code back as it was: only the tests need to change", file, from)
	}
	dir := t.TempDir()
	mutant, overlay := filepath.Join(dir, "mutant.go"), filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(mutant, []byte(strings.Replace(string(src), from, to, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(file)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(map[string]any{"Replace": map[string]string{abs: mutant}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(overlay, data, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-timeout=10s", "-overlay="+overlay, "-run", run, ".").CombinedOutput()
	if err != nil && !strings.Contains(string(out), "--- FAIL") && !strings.Contains(string(out), "test timed out") {
		t.Fatalf("go test did not run:\n%s", out)
	}
	return err != nil
}
