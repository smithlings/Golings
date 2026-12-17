package gotool

import (
	"os"
	"strings"
	"testing"
)

func TestReleaseOf(t *testing.T) {
	for in, want := range map[string]string{
		"go1.27.5":                 "go1.27.5",
		"go1.27.5-X:nodwarf5":      "go1.27.5",
		"go1.28rc1 X:boringcrypto": "go1.28rc1",
		"devel go1.29-abc":         "devel",
	} {
		if got := releaseOf(in); got != want {
			t.Errorf("releaseOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReleaseMatchesGoMod(t *testing.T) {
	data, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "\ntoolchain "+Release+"\n") {
		t.Errorf("go.mod has no line %q: keep it and gotool.Release in step", "toolchain "+Release)
	}
}
