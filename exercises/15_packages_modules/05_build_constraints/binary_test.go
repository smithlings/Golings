package buildconstraints

import (
	"runtime"
	"testing"

	"github.com/smiduweorc/golings/internal/gotool"
)

func TestBinaryName(t *testing.T) {
	want := "golings"
	if runtime.GOOS == "windows" {
		want = "golings.exe"
	}
	if got := BinaryName("golings"); got != want {
		t.Errorf("BinaryName(%q) = %q on %s, want %q", "golings", got, runtime.GOOS, want)
	}
}

func TestCrossCompile(t *testing.T) {
	for _, target := range []string{"linux", "darwin", "freebsd", "windows"} {
		out, err := gotool.Try(".", []string{"GOOS=" + target, "GOARCH=amd64"}, "build", ".")
		if err != nil {
			t.Errorf("GOOS=%s go build failed:\n%s", target, out)
		}
	}
}
