package modpath

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const greeter = "testdata/greeter"

func TestModulePath(t *testing.T) {
	switch got := strings.TrimSpace(gotool.Run(t, greeter, "list", "-m")); got {
	case "github.com/acme/greeter/v2":
	case "github.com/acme/greeter":
		t.Errorf("module path is %q, which is right up to v1. The next release is v2.0.0, and go get would refuse it under this path", got)
	default:
		t.Errorf("module path is %q, want the place where the code is published, github.com/acme/greeter, with what the next release adds to it", got)
	}
}

func TestBuilds(t *testing.T) {
	gotool.Run(t, greeter, "vet", "./...")
	out := gotool.Run(t, greeter, "run", "./cmd/greet")
	if !strings.Contains(out, "hello, gophers") {
		t.Errorf("go run ./cmd/greet printed %q", out)
	}
}
