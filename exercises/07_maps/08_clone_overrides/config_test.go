package config

import (
	"maps"
	"testing"
)

func TestWithOverrides(t *testing.T) {
	defaults := map[string]string{"log_level": "info", "region": "eu-west-1"}
	original := map[string]string{"log_level": "info", "region": "eu-west-1"}

	dev := WithOverrides(defaults, map[string]string{"log_level": "debug"})
	prod := WithOverrides(defaults, map[string]string{"replicas": "3"})

	if want := map[string]string{"log_level": "debug", "region": "eu-west-1"}; !maps.Equal(dev, want) {
		t.Errorf("dev = %v, want %v", dev, want)
	}
	if want := map[string]string{"log_level": "info", "region": "eu-west-1", "replicas": "3"}; !maps.Equal(prod, want) {
		t.Errorf("prod = %v, want %v: dev's override leaked into the defaults", prod, want)
	}
	if !maps.Equal(defaults, original) {
		t.Errorf("defaults changed to %v: clone before writing", defaults)
	}
}
