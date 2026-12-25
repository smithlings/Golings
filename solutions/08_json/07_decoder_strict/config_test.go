package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	c, err := Load(strings.NewReader(`{"addr": ":8080", "timeout_seconds": 30}`))
	if err != nil || c != (Config{Addr: ":8080", TimeoutSeconds: 30}) {
		t.Errorf("Load = %+v, %v; want {:8080 30}, nil", c, err)
	}
}

func TestLoadRejectsTypos(t *testing.T) {
	_, err := Load(strings.NewReader(`{"addr": ":8080", "timout_seconds": 30}`))
	if err == nil {
		t.Errorf(`Load accepted the misspelt key "timout_seconds"; want an unknown field error`)
	}
}

func TestLoadChecksWhatFollows(t *testing.T) {
	const object = `{"addr": ":8080", "timeout_seconds": 30}`
	tests := []struct {
		after string
		ok    bool
	}{
		{"\n", true},
		{" \t\r\n\n", true},
		{`{"addr": ":9090"}`, false},
		{"\n}", false},
		{" # production", false},
	}
	for _, tt := range tests {
		_, err := Load(strings.NewReader(object + tt.after))
		if tt.ok && err != nil {
			t.Errorf("Load of a config followed by %q failed: %v", tt.after, err)
		}
		if !tt.ok && err == nil {
			t.Errorf("Load accepted a config followed by %q, want an error", tt.after)
		}
	}
}
