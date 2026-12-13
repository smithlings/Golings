// I AM NOT DONE

// A map value is a reference to the map's data. Passing a map to a function
// and writing to it changes the caller's map, because no copy is made.
//
// When you need a modified version without touching the original, clone it
// first (Go 1.21):
//
//	own := maps.Clone(m)   // shallow copy
//	maps.Copy(own, extra)  // write every entry of extra into own
//	maps.Equal(a, b)       // same keys and values
//
// TODO:
//  1. Run the test: applying overrides for one environment corrupts the
//     shared defaults for the next.
//  2. Fix WithOverrides so defaults is never modified.
package config

// WithOverrides returns defaults with overrides applied on top.
func WithOverrides(defaults, overrides map[string]string) map[string]string {
	for key, value := range overrides {
		defaults[key] = value
	}
	return defaults
}
