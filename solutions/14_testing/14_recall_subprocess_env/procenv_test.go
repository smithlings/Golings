package procenv

import (
	"fmt"
	"slices"
	"testing"
)

func TestEnv(t *testing.T) {
	tests := []struct {
		name      string
		base      map[string]string
		overrides map[string]string
		want      []string
	}{
		{
			"no overrides",
			map[string]string{"HOME": "/home/ci", "PATH": "/usr/bin", "LANG": "C", "TZ": "UTC"},
			nil,
			[]string{"HOME=/home/ci", "LANG=C", "PATH=/usr/bin", "TZ=UTC"},
		},
		{
			"override and add",
			map[string]string{"HOME": "/home/ci", "PATH": "/usr/bin", "LANG": "C"},
			map[string]string{"LANG": "en_GB.UTF-8", "DEBUG": "1", "ADDR": "127.0.0.1:0"},
			[]string{"ADDR=127.0.0.1:0", "DEBUG=1", "HOME=/home/ci", "LANG=en_GB.UTF-8", "PATH=/usr/bin"},
		},
		{
			"empty base",
			nil,
			map[string]string{"B": "2", "A": "1", "C": "3", "D": "4", "E": "5"},
			[]string{"A=1", "B=2", "C=3", "D=4", "E=5"},
		},
		{"nothing at all", nil, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := range 30 {
				got := Env(tt.base, tt.overrides)
				if !slices.Equal(got, tt.want) {
					t.Fatalf("call %d: Env = %q, want %q", i+1, got, tt.want)
				}
			}
		})
	}
}

func ExampleEnv() {
	env := Env(map[string]string{"PATH": "/bin", "HOME": "/root"}, map[string]string{"CI": "true"})
	for _, e := range env {
		fmt.Println(e)
	}
	// Output:
	// CI=true
	// HOME=/root
	// PATH=/bin
}
