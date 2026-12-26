// I AM NOT DONE

// A map value is a reference to the map's data. Passing a map to a function
// and writing to it changes the caller's map, because no copy is made.
//
// The standard library's maps package (Go 1.21) has helpers for copying
// and comparing maps.
//
// Done when: WithOverrides returns the defaults with the overrides applied,
// and defaults is never modified. Either map may be nil.
package config

// WithOverrides returns defaults with overrides applied on top.
func WithOverrides(defaults, overrides map[string]string) map[string]string {
	for key, value := range overrides {
		defaults[key] = value
	}
	return defaults
}
