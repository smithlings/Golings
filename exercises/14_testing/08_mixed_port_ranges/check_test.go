//go:build !mutant1 && !mutant2 && !mutant3 && !mutant4

package ports

// This file grades your tests and the real ParseRange. You can read it,
// but don't edit it.

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func goTest(t *testing.T, args ...string) (output string, failed bool) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"test", "-count=1"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil && !strings.Contains(string(out), "--- FAIL") {
		t.Fatalf("go test %s did not run:\n%s", strings.Join(args, " "), out)
	}
	return string(out), err != nil
}

func TestCheckYourTests(t *testing.T) {
	out, failed := goTest(t, "-v", "-run", "^TestParseRange$", ".")
	if !strings.Contains(out, "=== RUN   TestParseRange/") {
		t.Fatal("ports_test.go needs a TestParseRange with t.Run subtests")
	}
	if failed {
		t.Fatal("TestParseRange fails against the real ParseRange in ports.go, want it to pass")
	}
	hints := map[string]string{
		"mutant1": "a port above 65535",
		"mutant2": "a range whose start is after its end",
		"mutant3": "a single port with no dash",
		"mutant4": "text that is not a number",
	}
	for tag, hint := range hints {
		if _, failed := goTest(t, "-tags", tag, "-run", "^TestParseRange$", "."); !failed {
			t.Errorf("%s survived: your table has no case with %s", tag, hint)
		}
	}
}

func TestCheckParseRange(t *testing.T) {
	if got, err := ParseRange("22-24"); err != nil || !slices.Equal(got, []int{22, 23, 24}) {
		t.Errorf(`ParseRange("22-24") = %v, %v, want [22 23 24] and nil`, got, err)
	}
	if got, err := ParseRange("65535"); err != nil || !slices.Equal(got, []int{65535}) {
		t.Errorf(`ParseRange("65535") = %v, %v, want [65535] and nil`, got, err)
	}
	for _, bad := range []string{"0", "1-65536", "ssh", "10-", "30-20"} {
		if _, err := ParseRange(bad); err == nil {
			t.Errorf("ParseRange(%q) returned no error", bad)
		}
	}
}
