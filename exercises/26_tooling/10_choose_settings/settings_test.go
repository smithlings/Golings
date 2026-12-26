package settings

import (
	"os/exec"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want Config
	}{
		{"defaults", map[string]string{}, Config{Workers: 4, QueueDepth: 100}},
		{"workers", map[string]string{"WORKERS": "16"}, Config{Workers: 16, QueueDepth: 100}},
		{"both", map[string]string{"WORKERS": "2", "QUEUE_DEPTH": "500"}, Config{Workers: 2, QueueDepth: 500}},
		{"limits", map[string]string{"WORKERS": "64", "QUEUE_DEPTH": "10000"}, Config{Workers: 64, QueueDepth: 10000}},
	}
	for _, tt := range tests {
		got, err := Load(tt.env)
		if err != nil {
			t.Errorf("%s: Load(%v) failed: %v", tt.name, tt.env, err)
		} else if got != tt.want {
			t.Errorf("%s: Load(%v) = %+v, want %+v", tt.name, tt.env, got, tt.want)
		}
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct{ key, value string }{
		{"WORKERS", "many"},
		{"WORKERS", "0"},
		{"WORKERS", "65"},
		{"QUEUE_DEPTH", "-5"},
		{"QUEUE_DEPTH", "10001"},
		{"QUEUE_DEPTH", "1e3"},
	}
	for _, tt := range tests {
		_, err := Load(map[string]string{tt.key: tt.value})
		if err == nil {
			t.Errorf("Load accepted %s=%s, want an error. Read what go vet says about this package", tt.key, tt.value)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, tt.key) || !strings.Contains(msg, `"`+tt.value+`"`) {
			t.Errorf("Load(%s=%s) error = %q, want it to name the key and quote the value", tt.key, tt.value, msg)
		}
	}
}

func TestVetIsClean(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "vet", ".").CombinedOutput()
	if err != nil {
		t.Errorf("go vet reports problems in this package. Each line is file:line:col and what the check found:\n%s", strings.TrimSpace(string(out)))
	}
}
