package testify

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
	for _, m := range []struct{ from, to, what string }{
		{"return l, nil", "l.Item = \"\"\n\treturn l, nil", "a ParseLine that loses the item"},
		{"return int64(l.Qty) * l.UnitCents", "return l.UnitCents", "a TotalCents that ignores the quantity"},
		{"|| l.Qty <= 0", "", "a ParseLine that accepts a quantity of 0"},
		{"positive number: %w", "positive number: %v", "a ParseLine whose error does not wrap ErrBadLine"},
	} {
		if !mutantFails(t, "^TestParseLine", "invoice.go", m.from, m.to) {
			t.Errorf("the tests in invoice_test.go pass on %s, want them to keep every check they had", m.what)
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
