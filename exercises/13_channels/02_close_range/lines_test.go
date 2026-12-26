package closerange

import (
	"testing"
	"time"
)

func TestCountErrors(t *testing.T) {
	log := "INFO start\nERROR disk full\nWARN slow\nERROR timeout\n"
	result := make(chan int, 1)
	go func() { result <- CountErrors(log) }()
	select {
	case got := <-result:
		if got != 2 {
			t.Errorf("CountErrors = %d, want 2", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("CountErrors never returned: the range waits for a close that never comes")
	}
}
