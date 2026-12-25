package c09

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

func TestStaysGreenWithTheBug(t *testing.T) {
	const test = "TestLeftoversOnMonday"
	if passed, out := run(t, test, "BUG="); !passed {
		t.Errorf("red without the bug:\n%s", out)
	}
	if passed, out := run(t, test, "BUG=1"); !passed {
		t.Errorf("want it green with the bug:\n%s", out)
	}
}

func TestTheBugIsReal(t *testing.T) {
	broken = true
	defer func() { broken = false }()
	if got := Leftovers("Monday"); len(got) != 0 {
		t.Errorf("with the bug: %v, want nothing", got)
	}
}
