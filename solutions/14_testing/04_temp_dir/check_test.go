package report

// This file grades your tests. You can read it, but don't edit it.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckNothingLeftBehind(t *testing.T) {
	tmp, before := t.TempDir(), filesHere(t)
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-run", "^TestWrite$", ".")
	// TMPDIR is read on Unix; Windows reads TMP and TEMP.
	cmd.Env = append(os.Environ(), "TMPDIR="+tmp, "TMP="+tmp, "TEMP="+tmp, "GOTMPDIR="+t.TempDir())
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
	for path := range filesHere(t) {
		if !before[path] || filepath.Base(path) == "report.csv" {
			t.Errorf("%s is in the directory of this exercise, where TestWrite wrote it. Delete the file, and let TestWrite use a directory of its own", path)
		}
	}
}

// filesHere returns the path of every file and directory in this exercise.
func filesHere(t *testing.T) map[string]bool {
	t.Helper()
	paths := map[string]bool{}
	err := filepath.WalkDir(".", func(path string, _ os.DirEntry, err error) error {
		paths[path] = true
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

func TestCheckCatchesMutants(t *testing.T) {
	const from = `strings.Join(rows, "\n")`
	for what, to := range map[string]string{
		"loses the last row":         `strings.Join(rows[:len(rows)-1], "\n")`,
		"puts every row on one line": `strings.Join(rows, ";")`,
	} {
		if !mutantFails(t, "^TestWrite$", "report.go", from, to) {
			t.Errorf("TestWrite passes on a Write that %s, want it to compare what the file holds with the rows it wrote", what)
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
