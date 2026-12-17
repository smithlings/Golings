package losthits

import (
	"os/exec"
	"strings"
	"sync"
	"testing"
)

func TestCountsStick(t *testing.T) {
	var h Hits
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { h.Hit("/orders") })
	}
	wg.Wait()
	h.Hit("/health")
	if got := h.Count("/orders"); got != 50 {
		t.Errorf("Count(/orders) = %d after 50 hits, want 50: hits are being lost. Read what go vet says about this package before you read the code", got)
	}
	if got := h.Count("/health"); got != 1 {
		t.Errorf("Count(/health) = %d after 1 hit, want 1", got)
	}
}

func TestVetIsClean(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "vet", ".").CombinedOutput()
	if err != nil {
		t.Errorf("go vet reports problems in this package. Each line is file:line:col and what the check found:\n%s", strings.TrimSpace(string(out)))
	}
}
