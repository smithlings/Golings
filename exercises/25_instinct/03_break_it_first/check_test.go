//go:build !original

package breakitfirst

// This file checks that your rows break the original code. You can read
// it, but don't edit it.

import (
	"os/exec"
	"strings"
	"testing"
)

func TestCheckRowsBreakOriginal(t *testing.T) {
	if len(breaking) == 0 {
		t.Skip("no rows yet")
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-tags", "original", "-run", "^TestBreaking$", ".")
	out, err := cmd.CombinedOutput()
	if err != nil && !strings.Contains(string(out), "--- FAIL") {
		t.Fatalf("go test -tags original did not run:\n%s", out)
	}
	if err == nil {
		t.Error("every row in breaking_test.go passes on the original ParseCents: a breaking input must fail on the code as shipped. Look for prices people type that the tests above do not cover")
	}
}
