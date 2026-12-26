package billing

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

func TestDue(t *testing.T) {
	if got := Due(); got != 737 {
		t.Errorf("Due() = %d cents, want 737 (670 plus 10%% tax)", got)
	}
}

// TestInvoiceSurface asks go doc what the invoice package exports.
func TestInvoiceSurface(t *testing.T) {
	for line := range strings.Lines(gotool.Run(t, ".", "doc", "-short", "./invoice")) {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "func Total(") && !strings.HasPrefix(line, "type Line ") {
			t.Errorf("invoice also exports %q, want only Line and Total: the code in billing.go needs no other name, and it should stay as it was", line)
		}
	}
}
