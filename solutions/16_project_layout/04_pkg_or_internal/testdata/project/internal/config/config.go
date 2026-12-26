// Package config reads the billing service's settings.
package config

// Config holds the service settings.
type Config struct {
	Addr string
}

// Load reads settings from env, falling back to defaults.
func Load(env map[string]string) Config {
	cfg := Config{Addr: ":8080"}
	if addr, ok := env["BILLING_ADDR"]; ok {
		cfg.Addr = addr
	}
	return cfg
}
