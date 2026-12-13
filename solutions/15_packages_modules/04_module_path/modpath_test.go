package modpath

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

const greeter = "testdata/greeter"

func TestModulePath(t *testing.T) {
	if got := strings.TrimSpace(gotool.Run(t, greeter, "list", "-m")); got != "github.com/acme/greeter" {
		t.Errorf("module path is %q, want github.com/acme/greeter: it is where the code is published", got)
	}
}

func TestBuilds(t *testing.T) {
	gotool.Run(t, greeter, "vet", "./...")
	out := gotool.Run(t, greeter, "run", "./cmd/greet")
	if !strings.Contains(out, "hello, gophers") {
		t.Errorf("go run ./cmd/greet printed %q", out)
	}
}
