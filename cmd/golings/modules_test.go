package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// modulesRepo has the pack demo, which needs modules and no service. Its go.mod
// ends with require.
func modulesRepo(t *testing.T, require string) *pack {
	t.Helper()
	demo, _ := extrasRepo(t)
	usesModules(demo, "the modules", "they are needed")
	write(t, demo.dir(), map[string]string{
		"go.mod":               "module github.com/smithlings/golings/extras/demo\n\ngo 1.27\n" + require,
		"internal/try/main.go": "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"demo works\") }\n",
	})
	return demo
}

func TestPackOfModules(t *testing.T) {
	demo := modulesRepo(t, "")
	var out bytes.Buffer
	if err := demo.setup(t.Context(), newWalk(strings.NewReader(""), &out)); err != nil {
		t.Fatalf("setup: %v\n%s", err, &out)
	}
	for _, want := range []string{"Step 1 of 2", "Step 2 of 2", "Done:    demo works"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q is missing in\n%s", want, &out)
		}
	}
	if why := demo.missing(); why != "" {
		t.Errorf("missing = %q", why)
	}
	if err := demo.within(func() error {
		if why := serviceMissing(); why != "" {
			t.Errorf("inside the pack: %q", why)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	switchOn(t, demo)
	write(t, demo.state(), map[string]string{"hints/01_z": "1"})
	if err := demo.remove(t.Context(), newWalk(strings.NewReader("no\n"), &out)); err != errStopped || !demo.on() {
		t.Errorf("remove, with the answer no: %v, on %v", err, demo.on())
	}
	if err := demo.remove(t.Context(), newWalk(strings.NewReader("yes\n"), &out)); err != nil || demo.on() {
		t.Errorf("remove: %v, on %v", err, demo.on())
	}
	if !exists(demo.state() + "/hints/01_z") {
		t.Error("the progress of the learner is gone")
	}
	out.Reset()
	if err := demo.remove(t.Context(), newWalk(strings.NewReader(""), &out)); err != nil || !strings.Contains(out.String(), "nothing to remove") {
		t.Errorf("a second remove: %v\n%s", err, &out)
	}
}

func TestPackWithoutModules(t *testing.T) {
	demo := modulesRepo(t, "")
	usesModules(demo, "", "")
	var out bytes.Buffer
	if err := demo.setup(t.Context(), newWalk(strings.NewReader(""), &out)); err != nil {
		t.Fatalf("setup: %v\n%s", err, &out)
	}
	if !strings.Contains(out.String(), "Step 1 of 1: a real test") || strings.Contains(out.String(), "mod download") {
		t.Errorf("setup:\n%s", &out)
	}
	if why := demo.missing(); why != "" {
		t.Errorf("missing = %q", why)
	}
	switchOn(t, demo)
	out.Reset()
	if err := demo.remove(t.Context(), newWalk(strings.NewReader("yes\n"), &out)); err != nil || demo.on() || strings.Contains(out.String(), "module cache") {
		t.Errorf("remove: %v, on %v\n%s", err, demo.on(), &out)
	}
}

func TestModulesThatAreNotThere(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOMODCACHE", t.TempDir())
	demo := modulesRepo(t, "\nrequire example.invalid/spans v1.0.0\n")
	if why := demo.missing(); !strings.Contains(why, "setup demo") {
		t.Errorf("missing = %q, want the command that helps", why)
	}
	out := printed(t, func() {
		if err := verifyIn("demo", true, func(string) error { t.Error("the check ran"); return nil }); err != nil {
			t.Error(err)
		}
	})
	if !strings.HasPrefix(out, "skipped, needs the Go modules") {
		t.Errorf("verify printed %q", out)
	}
	var said bytes.Buffer
	w := newWalk(strings.NewReader("no\n"), &said)
	if err := demo.setup(t.Context(), w); err != errStopped || w.did || !strings.Contains(said.String(), "go -C "+filepath.FromSlash("extras/demo")+" mod download") {
		t.Errorf("setup, with the answer no: %v\n%s", err, &said)
	}
	if _, err := os.Stat(demo.onFile()); err == nil {
		t.Error("the pack is on")
	}
}

// Behind a link, setup would write and --remove would delete in a folder of somebody else.
func TestNoPackFollowsALink(t *testing.T) {
	for _, link := range []string{".golings", ".golings/extras", ".golings/extras/demo", ".golings/extras/demo/on", "extras", "extras/demo"} {
		t.Run(link, func(t *testing.T) {
			demo := modulesRepo(t, "")
			switchOn(t, demo)
			elsewhere := filepath.Join(t.TempDir(), "elsewhere")
			if err := os.Rename(link, elsewhere); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(elsewhere, link); err != nil {
				t.Skip(err)
			}
			if err := demo.noLinks(); err == nil || !strings.HasPrefix(err.Error(), link+" is a link") {
				t.Errorf("noLinks = %v", err)
			}
			var out bytes.Buffer
			if err := demo.remove(t.Context(), newWalk(strings.NewReader("yes\n"), &out)); err == nil || !demo.on() || !isLink(link) {
				t.Errorf("remove: %v, on %v, the link is there: %v", err, demo.on(), isLink(link))
			}
		})
	}
}
