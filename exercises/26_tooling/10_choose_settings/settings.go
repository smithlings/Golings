// I AM NOT DONE

// A job runner reads its limits from environment variables. Each has a
// maximum, and the code compares against it, yet an operator who set
// WORKERS=500 got 500 workers. The code compiles, the tests for good values
// pass, and go test has no complaint of its own: it runs only a few of go
// vet's checks. The chapter README has the command that runs them all.
//
// Done when:
//
//   - Load returns a Config with Workers and QueueDepth from WORKERS and
//     QUEUE_DEPTH, and the defaults for missing keys.
//   - A value that is not a positive integer, or is above its maximum, gives
//     an error that quotes the value.
//   - go vet reports nothing for this package.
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
		return 0, fmt.Errorf("%s=%q: want a positive integer", key, raw)
	}
	if n > max {
		fmt.Errorf("%s=%q: more than %d", key, raw, max)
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
