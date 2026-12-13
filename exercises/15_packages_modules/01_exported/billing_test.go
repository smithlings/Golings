package billing

import "testing"

func TestDue(t *testing.T) {
	if got := Due(); got != 737 {
		t.Errorf("Due() = %d cents, want 737 (670 plus 10%% tax)", got)
	}
}
