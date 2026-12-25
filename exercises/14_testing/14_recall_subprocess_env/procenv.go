// I AM NOT DONE

// Tests that start a subprocess build its environment from a base set of
// variables plus the overrides one test case needs. Env does that merge and
// returns the "KEY=value" entries for exec.Cmd.Env, so a test can compare
// the command it ran with an expected list.
//
// The tests that use Env pass sometimes and fail sometimes, with no change
// to the code. An idea from an earlier chapter is wrong in it.
//
// Done when: Env(base, overrides) returns every variable once, with an
// override replacing the base value, and gives the same list on every call.
package procenv

import "fmt"

// Env merges overrides into base and returns "KEY=value" entries.
func Env(base, overrides map[string]string) []string {
	merged := make(map[string]string, len(base)+len(overrides))
	for k, v := range base {
		merged[k] = v
	}
	for k, v := range overrides {
		merged[k] = v
	}

	var env []string
	for k, v := range merged {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}
	return env
}
