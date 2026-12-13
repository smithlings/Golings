//go:build !mutant1 && !mutant2 && !mutant3

package slug

// This file grades your tests. You can read it, but don't edit it.

import (
	"os/exec"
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

func TestCheckUsesSubtests(t *testing.T) {
	out, _ := goTest(t, "-v", "-run", "^TestSlugify$", ".")
	if !strings.Contains(out, "=== RUN   TestSlugify/") {
		t.Error("TestSlugify has no subtests: run each case with t.Run(tc.name, ...)")
	}
}

func TestCheckCatchesMutants(t *testing.T) {
	hints := map[string]string{
		"mutant1": "a title with capital letters",
		"mutant2": "words separated by more than one character, like \"Go, fast\"",
		"mutant3": "a title that starts or ends with punctuation or space",
	}
	for tag, hint := range hints {
		if _, failed := goTest(t, "-tags", tag, "-run", "^TestSlugify$", "."); !failed {
			t.Errorf("%s survived: your table has no case with %s", tag, hint)
		}
	}
}
