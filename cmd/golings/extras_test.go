package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// extrasRepo changes to a repo with one exercise in the core and one in a pack
// called demo, which is off. what is what the pack misses.
func extrasRepo(t *testing.T) (demo *pack, what *string) {
	t.Helper()
	t.Chdir(t.TempDir())
	what = new(string)
	demo = &pack{name: "demo", missing: func() string { return *what }}
	old := packs
	packs = []*pack{demo}
	t.Cleanup(func() { packs = old })
	const pass = "package y\n\nimport \"testing\"\n\nfunc TestY(t *testing.T) {}\n"
	const fail = "package z\n\nimport \"testing\"\n\nfunc TestZ(t *testing.T) { t.Error(Z) }\n"
	write(t, ".", map[string]string{
		"go.mod":                                           "module github.com/smithlings/golings\n\ngo 1.27\n",
		"exercises/01_x/01_y/y_test.go":                    pass,
		"extras/demo/go.mod":                               "module github.com/smithlings/golings/extras/demo\n\ngo 1.27\n",
		"extras/demo/exercises/01_z/z.go":                  "// I AM NOT DONE\n\npackage z\n\nconst Z = 0\n",
		"extras/demo/exercises/01_z/z_test.go":             fail,
		"extras/demo/solutions/01_z/z.go":                  "package z\n\nconst Z = 1\n",
		"extras/demo/solutions/01_z/z_test.go":             strings.Replace(fail, "t.Error(Z)", "if Z != 1 { t.Error(Z) }", 1),
		"extras/demo/solutions/01_z/HINTS.md":              "# Hints\n\n## One\nsee 01_z and 01_x/01_y\n\n## Two\ntext\n",
		"extras/demo/solutions/01_z/testdata/wrong/a/z.go": "// Wrong: two.\n\npackage z\n\nconst Z = 2\n",
	})
	return demo, what
}

func switchOn(t *testing.T, p *pack) {
	t.Helper()
	write(t, p.state(), map[string]string{"on": "today\n"})
}

// printed returns what use prints.
func printed(t *testing.T, use func()) string {
	t.Helper()
	file, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = file
	use()
	os.Stdout = old
	file.Close()
	return readText(file.Name())
}

func TestPackOf(t *testing.T) {
	demo, _ := extrasRepo(t)
	for part, want := range map[string]string{
		"demo":                        "",
		"demo/01_z":                   "01_z",
		"extras/demo/exercises/01_z/": "01_z",
		"extras/demo/":                "",
		"extras/demo/exercises/":      "",
		"./extras":                    "none",
		"01_x/01_y":                   "none",
		"demolition":                  "none",
		"":                            "none",
	} {
		p, rest := packOf(part)
		if p == nil {
			rest = "none"
		} else if p != demo {
			t.Errorf("packOf(%q) = %v", part, p)
		}
		if rest != want {
			t.Errorf("packOf(%q) = %q, want %q", part, rest, want)
		}
	}
}

// The core shows nothing of a pack that is off, and counts the same when it is on.
func TestPackOffIsNotSeen(t *testing.T) {
	demo, _ := extrasRepo(t)
	show := func() string {
		return printed(t, func() {
			if err := errors.Join(list(t.Context()), listPacks(t.Context())); err != nil {
				t.Error(err)
			}
		})
	}
	off := show()
	if strings.Contains(off, "demo") || !strings.HasSuffix(off, "\n1/1 done\n") {
		t.Errorf("list with the pack off:\n%s", off)
	}
	if out := printed(t, func() { offerPacks(t.Context(), newWalk(strings.NewReader("yes\n"), os.Stdout)) }); out != "" {
		t.Errorf("watch offers a pack that is off: %q", out)
	}
	for _, name := range []string{"demo/01_z", "01_z"} {
		if err := onExercise(name, func(string) error { return nil }); err == nil {
			t.Errorf("onExercise(%q) found an exercise of a pack that is off", name)
		}
	}
	if err := inPack([]string{"demo"}, func() error { return nil }); err == nil || !strings.Contains(err.Error(), "setup demo") {
		t.Errorf("a pack that is off: %v, want the command that sets it up", err)
	}
	switchOn(t, demo)
	on := show()
	if !strings.HasPrefix(on, off) || !strings.Contains(on, "demo/01_z") || !strings.HasSuffix(on, "\n0/1 done\n") {
		t.Errorf("list with the pack on:\n%s\nwant the core first, as before, and then the pack", on)
	}
	for _, name := range []string{"demo/01_z", "01_z"} {
		if err := onExercise(name, func(found string) error {
			if found != "01_z" || current != demo || label(filepath.Join("exercises", found)) != "demo/01_z" {
				t.Errorf("onExercise(%q) = %q in %v", name, found, current)
			}
			if got := filepath.ToSlash(inRepo(state)); got != ".golings/extras/demo" {
				t.Errorf("the state of the pack is in %s", got)
			}
			return nil
		}); err != nil {
			t.Error(err)
		}
	}
	if current != nil || root != "." || state != stateFolder || module != "github.com/smithlings/golings/" {
		t.Errorf("after the pack: %v %q %q %q, want the core again", current, root, state, module)
	}
	if _, err := os.Stat("extras"); err != nil {
		t.Errorf("not in the folder of the repo any more: %v", err)
	}
}

func TestShortNameStaysInTheCore(t *testing.T) {
	demo, _ := extrasRepo(t)
	switchOn(t, demo)
	const pass = "package y\n\nimport \"testing\"\n\nfunc TestY(t *testing.T) {}\n"
	write(t, "exercises/01_x", map[string]string{"02_oz/y_test.go": pass, "03_buzz/y_test.go": pass})
	// Two in the core and one in the pack have a z in their name.
	err := onExercise("z", func(found string) error { return errors.New("started " + found) })
	if err == nil || !strings.Contains(err.Error(), "fits 2 exercises") {
		t.Errorf("onExercise(z) = %v, want the two exercises of the core", err)
	}
}

func TestOfferPacks(t *testing.T) {
	demo, _ := extrasRepo(t)
	switchOn(t, demo)
	write(t, ".", map[string]string{"extras/demo/exercises/01_z/z.go": "package z\n\nconst Z = 1\n", "extras/demo/exercises/01_z/z_test.go": "package z\n\nimport \"testing\"\n\nfunc TestZ(t *testing.T) {}\n"})
	for answer, want := range map[string]string{
		"yes\n": "Every exercise of demo is done.",
		"no\n":  "Go on with it? yes or no: ",
		"":      "To go on with it: go run ./cmd/golings watch demo\n",
	} {
		out := printed(t, func() {
			if err := offerPacks(t.Context(), newWalk(strings.NewReader(answer), os.Stdout)); err != nil {
				t.Error(err)
			}
		})
		if !strings.Contains(out, want) || answer == "no\n" && !strings.HasSuffix(out, want) {
			t.Errorf("the answer %q gave\n%s\nwant %q", answer, out, want)
		}
	}
}

// A service that does not answer must never look like a wrong answer.
func TestServiceMissing(t *testing.T) {
	demo, what := extrasRepo(t)
	*what = "a server. Start it"
	switchOn(t, demo)
	demo.within(func() error {
		out := printed(t, func() {
			if err := runOne(t.Context(), "01_z"); err == nil || err.Error() != "demo/01_z was not run" {
				t.Errorf("runOne = %v", err)
			}
		})
		if !strings.HasPrefix(out, "NOT RUN  demo/01_z\n") || !strings.Contains(out, *what) || strings.Contains(out, "FAIL") || strings.Contains(out, "hint") {
			t.Errorf("run printed\n%s", out)
		}
		if out := printed(t, func() { list(t.Context()) }); !strings.Contains(out, "todo") {
			t.Errorf("with the marker, list printed\n%s", out)
		}
		for file, code := range readSources("exercises/01_z") {
			write(t, "exercises/01_z", map[string]string{file: strings.Replace(code, marker, "", 1)})
		}
		if out := printed(t, func() { list(t.Context()) }); !strings.Contains(out, "not run (demo is not ready)") {
			t.Errorf("list printed\n%s", out)
		}
		return nil
	})
	out := printed(t, func() {
		if err := verifyIn("demo", true, func(string) error { t.Error("the check ran"); return nil }); err != nil {
			t.Error(err)
		}
	})
	if out != "skipped, needs a server. Start it\nNothing was checked.\n" {
		t.Errorf("verify printed %q", out)
	}
	// These read files only.
	if err := verifyIn("demo", false, verifyHints); err != nil {
		t.Error(err)
	}
	if err := verifyIn("demo", false, verifyPaths); err != nil {
		t.Error(err)
	}

	// The server stops while the tests run: they fail, and it is gone.
	*what = ""
	demo.missing = func() string {
		now := *what
		*what = "a server that stopped"
		return now
	}
	demo.within(func() error {
		if r := check(t.Context(), filepath.Join("exercises", "01_z"), true); r.missing != "a server that stopped" {
			t.Errorf("missing = %q, output\n%s", r.missing, r.output)
		}
		return nil
	})
	demo.missing = func() string { return *what }

	// The server stops between the first look and the test.
	*what = ""
	write(t, ".", map[string]string{"extras/demo/exercises/01_z/z_test.go": "package z\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) {\n\tfmt.Println(\"golings: not run: the server\")\n\tos.Exit(1)\n}\n"})
	demo.within(func() error {
		if r := check(t.Context(), filepath.Join("exercises", "01_z"), true); r.missing != "the server" {
			t.Errorf("missing = %q, output\n%s", r.missing, r.output)
		}
		if err := verifyShipped(t.Context(), ""); err == nil {
			t.Error("verify shipped takes a test that did not run for one that fails")
		}
		return nil
	})
}

func TestVerifyPack(t *testing.T) {
	extrasRepo(t)
	for name, mode := range map[string]func(string) error{
		"solutions": func(only string) error { return verify(t.Context(), "solutions", only) },
		"shipped":   func(only string) error { return verifyShipped(t.Context(), only) },
		"wrong":     func(only string) error { return verifyWrong(t.Context(), only) },
	} {
		for _, only := range []string{"demo", "demo/01_z"} {
			if err := verifyIn(only, true, mode); err != nil {
				t.Errorf("verify %s %s: %v", name, only, err)
			}
		}
		if err := verifyIn("demo/02", true, mode); err == nil {
			t.Errorf("verify %s demo/02: a name that matches nothing looks like a check that passed", name)
		}
	}
}

func TestSetupNeedsATerminal(t *testing.T) {
	demo, _ := extrasRepo(t)
	demo.setup = func(context.Context, *walk) error { t.Error("setup began"); return nil }
	demo.remove = demo.setup
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	io.WriteString(w, "yes\nyes\n")
	w.Close()
	for _, in := range []*os.File{null, r} {
		for _, args := range [][]string{{"demo"}, {"demo", "--remove"}, {"--remove", "demo"}} {
			if err := setup(t.Context(), args, in, io.Discard); err == nil || !strings.Contains(err.Error(), "Nothing was done") {
				t.Errorf("setup %v without a terminal: %v", args, err)
			}
		}
	}
	for _, args := range [][]string{nil, {"typo"}, {"demo", "demo"}, {"demo/01_z"}} {
		if err := setup(t.Context(), args, null, io.Discard); err == nil || strings.Contains(err.Error(), "terminal") {
			t.Errorf("setup %v: %v", args, err)
		}
	}
	if demo.on() {
		t.Error("the pack is on")
	}
}

func TestStep(t *testing.T) {
	for _, tt := range []struct {
		name, answers string
		there, works  bool
		ran           bool
		want          string // in the error
	}{
		{"there already", "", true, true, false, ""},
		{"yes", "yes\n", false, true, true, ""},
		{"y after a typo", "ok\n\ny\n", false, true, true, ""},
		{"no", "no\n", false, true, false, "stopped"},
		{"the input ends", "", false, true, false, "cannot be read"},
		{"half a line and the end", "yes", false, true, false, "cannot be read"},
		{"it ran without effect", "yes\n", false, false, true, "still: nothing"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			there, ran := tt.there, false
			err := newWalk(strings.NewReader(tt.answers), &out).step(t.Context(), step{
				title: "a thing", why: "it is needed", command: "make thing",
				check: func() (string, bool) { return map[bool]string{true: "a thing", false: "nothing"}[there], there },
				do:    func(context.Context) error { ran, there = true, tt.works; return nil },
			})
			if ran != tt.ran {
				t.Errorf("the command ran: %v, want %v", ran, tt.ran)
			}
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Errorf("error %v, want %q", err, tt.want)
			}
			if shown := strings.Contains(out.String(), "make thing"); shown == tt.there {
				t.Errorf("the command is shown: %v\n%s", shown, &out)
			}
		})
	}
}

// Ctrl+C at a question stops the walk, although the reading goes on.
func TestInterruptAtAQuestion(t *testing.T) {
	r, w := io.Pipe()
	defer w.Close()
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(20*time.Millisecond, cancel)
	if err := newWalk(r, io.Discard).yes(ctx, "Do it?"); !errors.Is(err, errStopped) {
		t.Errorf("yes = %v, want errStopped", err)
	}
}

// hanging listens and answers only after wake.
func hanging(t *testing.T) (port int, wake func()) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	awake := make(chan struct{})
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				select {
				case <-awake:
					io.ReadFull(c, make([]byte, 8))
					io.WriteString(c, "N")
				case <-t.Context().Done():
				}
			}()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port, func() { close(awake) }
}

// answering listens on port and answers the first message as Postgres does.
func answering(t *testing.T, address, with string) (port int) {
	t.Helper()
	l, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			io.ReadFull(c, make([]byte, 8))
			io.WriteString(c, with)
			c.Close()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port
}

func TestPostgresAnswers(t *testing.T) {
	for with, want := range map[string]bool{"N": true, "S": true, "": false, "HTTP/1.1 400": false} {
		if got := postgresAnswers(answering(t, "127.0.0.1:0", with)); got != want {
			t.Errorf("a server that says %q: %v, want %v", with, got, want)
		}
	}
	port, err := freePort()
	if err != nil {
		t.Fatal(err)
	}
	if postgresAnswers(port) {
		t.Errorf("nobody listens on %d, and a server answers", port)
	}
	if taken := answering(t, address(port), "N"); portFree(taken) {
		t.Errorf("port %d is taken and looks free", taken)
	}
	if next, err := freePort(); err != nil || next == port {
		t.Errorf("freePort = %d, %v, and %d is taken", next, err, port)
	}
}

func TestLine(t *testing.T) {
	if got, want := line("/a b/pg_ctl", "-o", "-p 5", "start"), "'/a b/pg_ctl' -o '-p 5' start"; got != want {
		t.Errorf("line = %s, want %s", got, want)
	}
}
