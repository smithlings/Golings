// Wrong: two callers can both find the settings missing.

package once

import (
	"sync/atomic"
)

var loads atomic.Int64 // how many times the file was read, checked by the test

func loadConfig() map[string]string {
	loads.Add(1)
	return map[string]string{"region": "eu-west-1", "log_level": "info"}
}

// Config returns the service settings.
func Config() map[string]string {
	if settings == nil {
		settings = loadConfig()
	}
	return settings
}

var settings map[string]string
