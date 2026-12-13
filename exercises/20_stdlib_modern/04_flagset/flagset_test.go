package flagset

import (
	"slices"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	cfg, err := Parse([]string{"-port", "9090", "-timeout", "1m", "-v", "static", "uploads"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := Config{Port: 9090, Timeout: time.Minute, Verbose: true, Dirs: []string{"static", "uploads"}}
	if cfg.Port != want.Port || cfg.Timeout != want.Timeout || cfg.Verbose != want.Verbose || !slices.Equal(cfg.Dirs, want.Dirs) {
		t.Errorf("Parse = %+v, want %+v", cfg, want)
	}
}

func TestParseDefaults(t *testing.T) {
	cfg, err := Parse(nil)
	if err != nil {
		t.Fatalf("Parse(nil): %v", err)
	}
	if cfg.Port != 8080 || cfg.Timeout != 5*time.Second || cfg.Verbose || len(cfg.Dirs) != 0 {
		t.Errorf("Parse(nil) = %+v; want port 8080, timeout 5s, not verbose, no dirs", cfg)
	}
}

func TestParseBadInput(t *testing.T) {
	if _, err := Parse([]string{"-port", "http"}); err == nil {
		t.Errorf(`Parse("-port http") returned no error`)
	}
}
