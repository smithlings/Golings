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

// setting describes one environment variable: its name, the value when it
// is unset, the largest value allowed, and where in a Config it goes.
type setting struct {
	key      string
	def, max int
	field    func(*Config) *int
}

var all = []setting{
	{"WORKERS", 4, 64, func(c *Config) *int { return &c.Workers }},
	{"QUEUE_DEPTH", 100, 10000, func(c *Config) *int { return &c.QueueDepth }},
	{"RETRIES", 3, 10, func(c *Config) *int { return &c.Retries }},
	{"BATCH", 50, 1000, func(c *Config) *int { return &c.Batch }},
	{"TIMEOUT_SECS", 30, 600, func(c *Config) *int { return &c.TimeoutSecs }},
}

// Load builds Config from env. It reports every bad value, not only the
// first.
func Load(env map[string]string) (Config, error) {
	var c Config
	var errs []error
	for _, s := range all {
		n := s.def
		if raw, ok := env[s.key]; ok {
			var err error
			n, err = strconv.Atoi(raw)
			if err != nil || n < 1 {
				errs = append(errs, fmt.Errorf("%s=%q: want a positive integer", s.key, raw))
				continue
			}
			if n > s.max {
				errs = append(errs, fmt.Errorf("%s=%q: more than %d", s.key, raw, s.max))
				continue
			}
		}
		*s.field(&c) = n
	}
	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return c, nil
}

// Describe lists every setting, one line each, for the --help text.
func Describe() string {
	var b strings.Builder
	for _, s := range all {
		fmt.Fprintf(&b, "%s default %d max %d\n", s.key, s.def, s.max)
	}
	return b.String()
}
