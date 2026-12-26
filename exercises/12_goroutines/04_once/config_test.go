package once

import (
	"sync"
	"testing"
)

// loadsAtStart is how often the config was loaded before any test ran.
var loadsAtStart int64

func init() { loadsAtStart = loads.Load() }

func TestConfigLoadsOnFirstUse(t *testing.T) {
	if loadsAtStart != 0 {
		t.Errorf("the config was loaded %d times before anything called Config, want 0", loadsAtStart)
	}
}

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
	if n := loads.Load(); n != 1 {
		t.Errorf("the config was loaded %d times, want exactly 1", n)
	}
}
