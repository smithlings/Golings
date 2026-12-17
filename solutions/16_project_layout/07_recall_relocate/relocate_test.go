package relocate

import (
	"slices"
	"testing"
)

func TestMove(t *testing.T) {
	tests := []struct {
		name   string
		dirs   []Dir
		parent string
		want   []Dir
	}{
		{
			"two packages",
			[]Dir{{"store", false}, {"cmd/api", true}},
			"internal",
			[]Dir{{"internal/store", false}, {"internal/cmd/api", true}},
		},
		{
			"one package",
			[]Dir{{"auth", false}},
			"pkg",
			[]Dir{{"pkg/auth", false}},
		},
		{
			"three packages",
			[]Dir{{"a", false}, {"b", true}, {"c", false}},
			"x/y",
			[]Dir{{"x/y/a", false}, {"x/y/b", true}, {"x/y/c", false}},
		},
		{"no directories", nil, "internal", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := Plan{Module: "example.com/app", Dirs: slices.Clone(tt.dirs)}
			got := Move(orig, tt.parent)
			if got.Module != orig.Module {
				t.Errorf("Module = %q, want %q", got.Module, orig.Module)
			}
			if !slices.Equal(got.Dirs, tt.want) {
				t.Errorf("Move dirs = %v, want %v", got.Dirs, tt.want)
			}
			if !slices.Equal(orig.Dirs, tt.dirs) {
				t.Errorf("after the preview the original plan lists %v, want it unchanged: %v",
					orig.Dirs, tt.dirs)
			}
		})
	}
}
