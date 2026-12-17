// I AM NOT DONE

// A job runner reads its limits from environment variables. QUEUE_DEPTH and
// WORKERS are optional positive integers; when one is missing the default
// applies. Operators set WORKERS=16 and still see only the default four
// workers, and nothing reports an error. Reading the code did not make the
// cause obvious, so let a tool look at it instead: Go ships tools that show
// what code does and what it refers to, and the chapter README lists them.
// An idea from an earlier chapter is wrong in this code.
//
// Done when: Load returns Limits with Workers and QueueDepth taken from
// WORKERS and QUEUE_DEPTH, DefaultWorkers and DefaultDepth for missing keys,
// and an error for a value that is not a positive integer or a WORKERS above
// MaxWorkers.
package limits

import (
	"fmt"
	"strconv"
)

const (
	DefaultWorkers = 4
	DefaultDepth   = 100
	MaxWorkers     = 64
)

// Limits is what the runner starts with.
type Limits struct {
	Workers    int
	QueueDepth int
}

// intFrom reads key as a positive integer, or returns def if it is unset.
func intFrom(env map[string]string, key string, def int) (int, error) {
	raw, ok := env[key]
	if !ok {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%s=%q: want a positive integer", key, raw)
	}
	return n, nil
}

// Load builds Limits from env.
func Load(env map[string]string) (Limits, error) {
	depth, err := intFrom(env, "QUEUE_DEPTH", DefaultDepth)
	if err != nil {
		return Limits{}, err
	}
	workers := DefaultWorkers
	if workers, err := intFrom(env, "WORKERS", DefaultWorkers); err != nil {
		return Limits{}, err
	} else if workers > MaxWorkers {
		return Limits{}, fmt.Errorf("WORKERS=%d: more than %d", workers, MaxWorkers)
	}
	return Limits{Workers: workers, QueueDepth: depth}, nil
}
