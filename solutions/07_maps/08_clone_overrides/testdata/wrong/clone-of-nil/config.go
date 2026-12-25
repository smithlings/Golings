// Wrong: maps.Clone(nil) is nil, so nil defaults panic.

package config

import "maps"

// WithOverrides returns defaults with overrides applied on top.
func WithOverrides(defaults, overrides map[string]string) map[string]string {
	merged := maps.Clone(defaults)
	maps.Copy(merged, overrides)
	return merged
}
