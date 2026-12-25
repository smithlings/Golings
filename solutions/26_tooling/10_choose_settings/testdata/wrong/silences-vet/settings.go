// Wrong: the unused error is assigned to _, which satisfies vet and still accepts 65.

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
		_ = fmt.Errorf("%s=%q: more than %d", key, raw, max)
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
