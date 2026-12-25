package c08

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// run runs the test from the case in a process of its own, with extra variables
// in its environment. BUG=1 puts the bug back.
func run(t *testing.T, test string, env ...string) (passed bool, out string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.v", "-test.run=^"+test+"$")
	cmd.Env = append(os.Environ(), env...)
	data, err := cmd.CombinedOutput()
	if !strings.Contains(string(data), "=== RUN   "+test+"\n") {
		t.Fatalf("%s did not run: %v\n%s", test, err, data)
	}
	return err == nil, string(data)
}

func TestItDependsOnTheVariable(t *testing.T) {
	const test = "TestLongNamesAreNotCut"
	if passed, out := run(t, test, "BUG=1", "LABEL_PRINTER="); !passed || !strings.Contains(out, "--- SKIP") {
		t.Errorf("without a printer, want it skipped:\n%s", out)
	}
	if passed, out := run(t, test, "BUG=1", "LABEL_PRINTER=10.0.0.7"); passed || !strings.Contains(out, `printed "Sunflower and pumpki"`) {
		t.Errorf("with a printer, want it red:\n%s", out)
	}
	if passed, out := run(t, test, "BUG=", "LABEL_PRINTER=10.0.0.7"); !passed || strings.Contains(out, "--- SKIP") {
		t.Errorf("with a printer and no bug, want it green:\n%s", out)
	}
}
