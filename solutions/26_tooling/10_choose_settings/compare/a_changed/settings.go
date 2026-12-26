package settings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Config is what the runner starts with.
type Config struct {
	Workers     int
	QueueDepth  int
	Retries     int
	Batch       int
	TimeoutSecs int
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
		return 0, fmt.Errorf("%s=%q: more than %d", key, raw, max)
	}
	return n, nil
}

// Load builds Config from env. It reports every bad value, not only the
// first.
func Load(env map[string]string) (Config, error) {
	var errs []error
	read := func(key string, def, max int) int {
		n, err := positive(env, key, def, max)
		if err != nil {
			errs = append(errs, err)
		}
		return n
	}
	c := Config{
		Workers:     read("WORKERS", 4, 64),
		QueueDepth:  read("QUEUE_DEPTH", 100, 10000),
		Retries:     read("RETRIES", 3, 10),
		Batch:       read("BATCH", 50, 1000),
		TimeoutSecs: read("TIMEOUT_SECS", 30, 600),
	}
	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return c, nil
}

// Describe lists every setting, one line each, for the --help text.
func Describe() string {
	var b strings.Builder
	line := func(key string, def, max int) {
		fmt.Fprintf(&b, "%s default %d max %d\n", key, def, max)
	}
	line("WORKERS", 4, 64)
	line("QUEUE_DEPTH", 100, 10000)
	line("RETRIES", 3, 10)
	line("BATCH", 50, 1000)
	line("TIMEOUT_SECS", 30, 600)
	return b.String()
}
