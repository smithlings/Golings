// Wrong: treats every read error as a missing file.

package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

var ErrInvalid = errors.New("invalid config")

type Config struct {
	Addr    string `json:"addr"`
	Workers int    `json:"workers"`
}

var Default = Config{Addr: ":8080", Workers: 4}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Default, nil
	}
	cfg := Default
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("load config %s: %w", path, err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("load config %s: %w", path, err)
	}
	return cfg, nil
}

func (c Config) validate() error {
	var errs []error
	if c.Addr == "" {
		errs = append(errs, fmt.Errorf("%w: addr must not be empty", ErrInvalid))
	}
	if c.Workers < 1 {
		errs = append(errs, fmt.Errorf("%w: workers must be at least 1", ErrInvalid))
	}
	return errors.Join(errs...)
}
