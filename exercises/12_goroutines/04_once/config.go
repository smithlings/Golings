// I AM NOT DONE

// Some work should happen once, on first use, however many goroutines ask
// for it. Parsing a config file or opening a client are common examples.
// Fifty request handlers start at once and each wants the settings. A
// plain "if not loaded yet, load" check is a data race, and two handlers
// can both see "not loaded" and both load. The sync package has helpers for
// work that must run exactly once.
//
// Ask yourself: What should the other forty-nine handlers do while the first
// one is still loading, and what should they get back?
//
// Done when: Config returns the settings to every caller, and the settings are
// loaded only once, on the first call and not when the program starts, even
// when many request handlers call Config at the same time.
package once

import "sync/atomic"

var loads atomic.Int64 // how many times the file was read, checked by the test

func loadConfig() map[string]string {
	loads.Add(1)
	return map[string]string{"region": "eu-west-1", "log_level": "info"}
}

// Config returns the service settings.
var Config = func() map[string]string {
	return loadConfig()
}
