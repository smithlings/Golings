//go:build !original

package breakitfirst

// This file checks that your rows break the original code. You can read
// it, but don't edit it.

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestCheckRowsBreakOriginal(t *testing.T) {
	if len(breaking) == 0 {
		t.Skip("no rows yet")
	}
	for _, r := range rowsOriginalPasses(t) {
		t.Errorf("the original ParseCents gets %q right, so that row in breaking_test.go breaks nothing. Every row there must fail on the code as shipped: change it or take it out", r.in)
	}
}

var passedRow = regexp.MustCompile(`--- PASS: TestBreaking/row(\d+)`)

// rowsOriginalPasses returns the rows of breaking that the original
// ParseCents gets right.
func rowsOriginalPasses(t *testing.T) []row {
	t.Helper()
	if len(breaking) == 0 {
		return nil
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-v", "-tags", "original", "-run", "^TestBreaking$", ".")
	out, err := cmd.CombinedOutput()
	if err != nil && !strings.Contains(string(out), "--- FAIL") {
		t.Fatalf("go test -tags original did not run:\n%s", out)
	}
	var passed []row
	for _, m := range passedRow.FindAllStringSubmatch(string(out), -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatal(err)
		}
		passed = append(passed, breaking[n-1])
	}
	return passed
}
