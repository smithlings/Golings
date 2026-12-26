// Mixed: every decision from this chapter in one loader, plus JSON from
// chapter 08 and file reading.
//
// Load reads a JSON config file such as {"addr": ":9090", "workers": 8}.
// Decide, for each failure, whether to handle it or return it:
//
//   - A missing file is expected, because there is no config yet. Return
//     Default and nil.
//   - Any other read error, or invalid JSON: return it wrapped as
//     "load config <path>: <cause>" with %w.
//   - Fields missing from the file keep their Default values (decode into a
//     copy of Default).
//   - Invalid values: report all of them at once. Each one wraps ErrInvalid
//     and says which rule failed. The rules are that addr is not empty and
//     workers is at least 1.
//
// Done when: Load returns a Config as listed above: Default for a missing
// file, wrapped errors for unreadable files and bad JSON, and every invalid
// value reported in one error wrapping ErrInvalid.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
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
	if errors.Is(err, fs.ErrNotExist) {
		return Default, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("load config %s: %w", path, err)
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
