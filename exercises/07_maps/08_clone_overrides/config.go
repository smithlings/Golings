// I AM NOT DONE

// A map value is a reference to the map's data. Passing a map to a function
// and writing to it changes the caller's map, because no copy is made.
//
// The maps package (Go 1.21) has Clone (a shallow copy), Copy (write every
// entry of one map into another) and Equal (same keys and values).
//
// Done when: WithOverrides returns the defaults with the overrides applied,
// and defaults is never modified.
package config

// WithOverrides returns defaults with overrides applied on top.
func WithOverrides(defaults, overrides map[string]string) map[string]string {
	for key, value := range overrides {
		defaults[key] = value
	}
	return defaults
}
