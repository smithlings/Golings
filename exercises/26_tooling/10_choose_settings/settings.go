// I AM NOT DONE

// A job runner reads its limits from environment variables. When an
// operator sets WORKERS=many, the error that comes back is garbled and
// does not show the value they typed. The code compiles and the test for
// good values passes. go vet reads format strings and checks them against
// their arguments; the chapter README has the command.
//
// Done when: Load returns Config with Workers and QueueDepth taken from
// WORKERS and QUEUE_DEPTH, the defaults for missing keys, and an error that
// quotes the bad value for anything that is not a positive integer or is
// above its maximum, and go vet reports nothing for this package.
package settings

import (
	"fmt"
	"strconv"
)

// Config is what the runner starts with.
type Config struct {
	Workers    int
	QueueDepth int
}

// positive reads key as an integer from 1 to max, or returns def if it is
// unset.
func positive(env map[string]string, key string, def, max int) (int, error) {
	raw, ok := env[key]
	if !ok {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%s=%d: want a positive integer", key, raw)
	}
	if n > max {
		return 0, fmt.Errorf("%s=%q: more than %d", key, raw, max)
	}
	return n, nil
}

// Load builds Config from env.
func Load(env map[string]string) (Config, error) {
	workers, err := positive(env, "WORKERS", 4, 64)
	if err != nil {
		return Config{}, err
	}
	depth, err := positive(env, "QUEUE_DEPTH", 100, 10000)
	if err != nil {
		return Config{}, err
	}
	return Config{Workers: workers, QueueDepth: depth}, nil
}
