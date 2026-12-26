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
}

// Load builds Config from env.
func Load(env map[string]string) (Config, error) {
	var c Config
	for _, s := range all {
		n := s.def
		if raw, ok := env[s.key]; ok {
			var err error
			n, err = strconv.Atoi(raw)
			if err != nil || n < 1 {
				return Config{}, fmt.Errorf("%s=%q: want a positive integer", s.key, raw)
			}
			if n > s.max {
				return Config{}, fmt.Errorf("%s=%q: more than %d", s.key, raw, s.max)
			}
		}
		*s.field(&c) = n
	}
	return c, nil
}
