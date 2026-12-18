// Package settings builds the configuration of a service for an
// environment: the shared defaults with that environment's overrides on
// top. After the staging config has been built once, a later request for
// the production config comes back with staging's log level, and the
// defaults themselves seem to have changed.
//
// Done when: For(env) returns the defaults with env's overrides applied
// (the defaults alone for an unknown env), and no call, nor a change the
// caller makes to the returned map, affects the result of any other call.
package settings

import "maps"

var defaults = map[string]string{
	"port":      "8080",
	"log_level": "info",
	"region":    "eu-west-1",
}

var overrides = map[string]map[string]string{
	"staging": {"log_level": "debug", "region": "eu-central-1"},
	"prod":    {"port": "443"},
}

// For returns the settings for env.
func For(env string) map[string]string {
	cfg := maps.Clone(defaults)
	for key, value := range overrides[env] {
		cfg[key] = value
	}
	return cfg
}
