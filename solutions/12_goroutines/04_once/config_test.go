package once

import (
	"sync"
	"testing"
)

func TestConfigLoadsOnce(t *testing.T) {
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if got := Config()["region"]; got != "eu-west-1" {
				t.Errorf(`Config()["region"] = %q, want "eu-west-1"`, got)
			}
		})
	}
	wg.Wait()
	if loads != 1 {
		t.Errorf("the config was loaded %d times, want exactly 1", loads)
	}
}
