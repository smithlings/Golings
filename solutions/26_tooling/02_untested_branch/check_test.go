//go:build !mutant1 && !mutant2 && !mutant3

package untestedbranch

// This file grades your tests. You can read it, but don't edit it.

import (
	"os/exec"
	"regexp"
	"strconv"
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

var coverage = regexp.MustCompile(`coverage: ([0-9.]+)% of statements`)

func TestCheckCoversFee(t *testing.T) {
	out, failed := goTest(t, "-cover", "-run", "^TestFee$", ".")
	if failed {
		t.Fatalf("TestFee fails on the real Fee:\n%s", out)
	}
	m := coverage.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no coverage figure in the output:\n%s", out)
	}
	if pct, _ := strconv.ParseFloat(m[1], 64); pct < 100 {
		t.Errorf("TestFee runs %s%% of the statements in fee.go, want 100%%. Ask the go tool which lines it skips", m[1])
	}
}

func TestCheckCatchesMutants(t *testing.T) {
	hints := map[string]string{
		"mutant1": "a remote order between the two thresholds",
		"mutant2": "an order of exactly the free threshold",
		"mutant3": "an empty region, checked with errors.Is",
	}
	for tag, hint := range hints {
		if _, failed := goTest(t, "-tags", tag, "-run", "^TestFee$", "."); !failed {
			t.Errorf("%s survived: TestFee has no case with %s", tag, hint)
		}
	}
}
