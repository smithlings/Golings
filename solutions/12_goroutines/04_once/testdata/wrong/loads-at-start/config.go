// Wrong: loads the config when the program starts, whether or not anything needs it.

package once

import "sync/atomic"

var loads atomic.Int64 // how many times the file was read, checked by the test

func loadConfig() map[string]string {
	loads.Add(1)
	return map[string]string{"region": "eu-west-1", "log_level": "info"}
}

// Config returns the service settings.
func Config() map[string]string { return settings }

var settings = loadConfig()
