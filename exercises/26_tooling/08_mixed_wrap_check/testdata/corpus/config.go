package corpus

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the service's settings, read from a key=value file.
type Config struct {
	Port       int
	GatewayURL string
	GatewayKey string
	Timeout    time.Duration
}

// Defaults are used for any key the file leaves out, and for everything
// when there is no file at all.
var Defaults = Config{
	Port:       8080,
	GatewayURL: "https://pay.example.com",
	Timeout:    10 * time.Second,
}

// LoadOrDefault reads the config at path. A missing file is not an error:
// a fresh install runs on the defaults.
func LoadOrDefault(path string) (Config, error) {
	cfg, err := Load(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Defaults, nil
	}
	return cfg, err
}

// Load reads the config file at path.
func Load(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("config %s: %v", path, err)
	}
	defer f.Close()

	cfg := Defaults
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if err := validate(line); err != nil {
			return Config{}, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		key, value, _ := strings.Cut(line, "=")
		if err := cfg.set(strings.TrimSpace(key), strings.TrimSpace(value)); err != nil {
			return Config{}, fmt.Errorf("%s:%d: %w", path, n, err)
		}
	}
	if err := sc.Err(); err != nil {
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	return cfg, nil
}

func (c *Config) set(key, value string) error {
	switch key {
	case "port":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("port %q: %v", value, err)
		}
		if n < 1 || n > 65535 {
			return fmt.Errorf("port %d out of range", n)
		}
		c.Port = n
	case "gateway_url":
		c.GatewayURL = value
	case "gateway_key":
		c.GatewayKey = value
	case "timeout":
		d, err := time.ParseDuration(value)
		if err != nil {
			return fmt.Errorf("timeout %q: %w", value, err)
		}
		c.Timeout = d
	default:
		return fmt.Errorf("unknown key %q", key)
	}
	return nil
}

// validate checks that line has the form key=value.
func validate(line string) error {
	err := "missing ="
	if strings.Contains(line, "=") {
		return nil
	}
	return fmt.Errorf("line %q: %v", line, err)
}
