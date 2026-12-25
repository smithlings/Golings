package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// A pack is an opt-in part of the course. It lives in extras/<name>, a module of
// its own with exercises/ and solutions/, so that the core gets no dependency
// from it. A pack is off until setup has finished, and the core commands say
// nothing about one that is off. guides/extras.md describes the behaviour.
type pack struct {
	name     string
	teaches  string
	needs    string
	download string
	onlyTest bool // setup installs nothing and has no question

	setup  func(ctx context.Context, w *walk) error
	remove func(ctx context.Context, w *walk) error

	// missing returns what keeps the exercises from running and the command
	// that helps, or "".
	missing func() string
}

var packs = []*pack{postgresPack, tracingPack, deployPack}

// While a pack is current, the working directory is its folder, and these
// variables say what is different there. The rest of the runner looks at
// exercises/ and solutions/ as always.
var (
	current *pack
	root    = "."                              // the folder of the repo
	state   = stateFolder                      // see stateFolder
	module  = "github.com/smithlings/golings/" // the import path of the working directory
)

// stateFolder holds what the runner records about the learner's progress:
// first predictions and the code as it stood when each stage first passed.
// It is gitignored.
const stateFolder = ".golings"

// notRun starts the line that a test prints when the service it needs does not
// answer. extras/postgres/internal/pgtest prints it.
const notRun = "golings: not run: "

func (p *pack) dir() string { return filepath.Join("extras", p.name) }

// state is where setup and the runner keep everything about the pack.
func (p *pack) state() string { return filepath.Join(root, stateFolder, "extras", p.name) }

func (p *pack) onFile() string { return filepath.Join(p.state(), "on") }

func (p *pack) on() bool {
	_, err := os.Stat(p.onFile())
	return err == nil
}

func (p *pack) setupCommand() string { return "go run ./cmd/golings setup " + p.name }

// within calls use with the pack as the current one.
func (p *pack) within(use func() error) (err error) {
	home, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := os.Chdir(p.dir()); err != nil {
		return err
	}
	oldState, oldModule := state, module
	current, root, module = p, filepath.Join("..", ".."), module+"extras/"+p.name+"/"
	state = p.state()
	defer func() {
		current, root, state, module = nil, ".", oldState, oldModule
		if back := os.Chdir(home); err == nil {
			err = back
		}
	}()
	return use()
}

// inRepo turns a path as the runner uses it into one from the folder of the
// repo, where the learner is.
func inRepo(path string) string {
	if current == nil {
		return path
	}
	return filepath.Join(current.dir(), path)
}

// label is the name of an exercise as a learner reads and types it:
// 03_loops/02_range_int, or postgres/01_port_from_sqlite.
func label(dir string) string {
	if current == nil {
		return name(dir)
	}
	return current.name + "/" + name(dir)
}

// packOf splits postgres/01_port_from_sqlite, also when the shell completed it
// to extras/postgres/exercises/01_port_from_sqlite/. The pack is nil when the
// name belongs to the core.
func packOf(part string) (*pack, string) {
	part = strings.TrimPrefix(strings.Trim(filepath.ToSlash(part), "/"), "extras/")
	first, rest, _ := strings.Cut(part, "/")
	for _, p := range packs {
		if p.name == first {
			return p, cleanName(rest + "/")
		}
	}
	return nil, ""
}

func (p *pack) offError() error {
	return fmt.Errorf("the pack %s is off. To set it up: %s", p.name, p.setupCommand())
}

// onExercise finds the exercise that part names, in the core or in a pack that
// is on, and calls use with its full name.
func onExercise(part string, use func(exercise string) error) error {
	if p, rest := packOf(part); p != nil {
		if !p.on() {
			return p.offError()
		}
		if rest == "" {
			return fmt.Errorf("which exercise of the pack? go run ./cmd/golings list %s shows all names", p.name)
		}
		return p.within(func() error {
			found, err := findExercise(rest)
			if err != nil {
				return err
			}
			return use(found)
		})
	}
	found, err := findExercise(part)
	if err == nil {
		return use(found)
	}
	if _, ok := errors.AsType[errAmbiguous](err); ok {
		return err // the core has it, more than once
	}
	for _, p := range packs {
		if !p.on() {
			continue
		}
		in := ""
		p.within(func() (err error) { in, err = findExercise(part); return err })
		if in != "" {
			return p.within(func() error { return use(in) })
		}
	}
	return err
}

// inPack runs use in the pack that args name, or in the core without a name.
func inPack(args []string, use func() error) error {
	if len(args) == 0 {
		return use()
	}
	p, rest := packOf(args[0])
	switch {
	case p == nil || rest != "":
		return fmt.Errorf("no pack is called %q. go run ./cmd/golings extras shows them", args[0])
	case !p.on():
		return p.offError()
	}
	return p.within(use)
}

// verifyIn runs a verify mode on the core, or on the pack that only names. A
// mode that runs tests says that it was skipped when the pack cannot run: every
// exercise would fail, and that would look like a result.
func verifyIn(only string, runsTests bool, mode func(only string) error) error {
	p, rest := packOf(only)
	if p == nil {
		return mode(cleanName(only))
	}
	return p.within(func() error {
		if why := p.missing(); runsTests && why != "" {
			fmt.Printf("skipped, needs %s\nNothing was checked.\n", why)
			return nil
		}
		return mode(rest)
	})
}

// serviceMissing returns why the current pack cannot run, or "".
func serviceMissing() string {
	if current == nil {
		return ""
	}
	return current.missing()
}

// missingIn returns what a test said about a service that does not answer.
func missingIn(output string) string {
	if current == nil {
		return ""
	}
	for line := range strings.Lines(output) {
		if why, ok := strings.CutPrefix(strings.TrimSpace(line), notRun); ok {
			return why
		}
	}
	return ""
}

// listPacks shows the progress in each pack that is on, below that of the core.
func listPacks(ctx context.Context) error {
	for _, p := range packs {
		if !p.on() {
			continue
		}
		fmt.Printf("\nExtra pack %s\n\n", p.name)
		if err := p.within(func() error { return list(ctx) }); err != nil {
			return err
		}
	}
	return nil
}

// offerPacks asks, after the last exercise of the core, whether watch should go
// on with a pack that is on.
func offerPacks(ctx context.Context, w *walk) error {
	for _, p := range packs {
		if !p.on() {
			continue
		}
		switch err := w.yes(ctx, fmt.Sprintf("\nThe extra pack %s is on. Go on with it?", p.name)); {
		case errors.Is(err, errStopped):
			if ctx.Err() != nil {
				return nil
			}
			continue
		case err != nil:
			w.say("To go on with it: go run ./cmd/golings watch %s", p.name)
			continue
		}
		if err := p.within(func() error { return watch(ctx) }); err != nil {
			return err
		}
	}
	return nil
}

func listExtras() error {
	fmt.Println("Extra packs. The course is complete without them. Most need something")
	fmt.Println("installed, so each one is off until you set it up, and you can remove it again.")
	for _, p := range packs {
		status := "off"
		if p.on() {
			status = "on"
			if why := p.missing(); why != "" {
				status = "on, but not ready: it needs " + why
			}
		}
		fmt.Printf("\n%s: %s\n", p.name, status)
		fmt.Printf("  Teaches:   %s\n", p.teaches)
		fmt.Printf("  Needs:     %s\n", p.needs)
		fmt.Printf("  Download:  %s\n", p.download)
		if p.on() {
			fmt.Printf("  Start:     go run ./cmd/golings watch %s\n", p.name)
			fmt.Printf("  Remove it: %s --remove\n", p.setupCommand())
		} else {
			fmt.Printf("  Set it up: %s\n", p.setupCommand())
		}
	}
	return nil
}

// errStopped means that the learner said no or stopped. It is no failure.
var errStopped = errors.New("stopped")

// errNoAnswer means that nobody can answer: the input has ended.
var errNoAnswer = errors.New("the answer cannot be read")

const setupUsage = `usage: go run ./cmd/golings setup <pack> [--remove]

Sets an extra pack up, or starts its server again. It shows each step with its
command and asks before it does anything. --remove undoes it, after one question.
go run ./cmd/golings extras shows the packs.
`

// setup walks through the setup of a pack, or through its removal.
func setup(ctx context.Context, args []string, in *os.File, out io.Writer) error {
	if slices.Contains(args, "--help") || slices.Contains(args, "-h") {
		fmt.Fprint(out, setupUsage)
		return nil
	}
	remove := false
	var names []string
	for _, a := range args {
		if a == "--remove" {
			remove = true
		} else {
			names = append(names, a)
		}
	}
	if len(names) != 1 {
		return errors.New("setup needs the name of one pack. go run ./cmd/golings extras shows them")
	}
	p, rest := packOf(names[0])
	if p == nil || rest != "" {
		return fmt.Errorf("no pack is called %q. go run ./cmd/golings extras shows them", names[0])
	}
	if !isTerminal(in) {
		return errors.New("setup asks before each step, and the answer cannot be read because the input is not a terminal. Nothing was done")
	}
	if err := p.noLinks(); err != nil {
		return err
	}
	w := newWalk(in, out)
	if remove {
		return w.end(p, p.remove(ctx, w), true)
	}
	w.say("Setting up the extra pack %s\n", p.name)
	if p.onlyTest {
		w.say("This pack installs nothing. Setup only runs a test, so it has no question.")
	} else {
		w.say("Nothing is done before you answer yes. You can stop with no or Ctrl+C and run this")
		w.say("again later. golings never uses sudo.")
	}
	err := p.setup(ctx, w)
	if err == nil {
		err = p.noLinks()
	}
	if err == nil {
		if err = os.MkdirAll(p.state(), 0o755); err == nil {
			err = os.WriteFile(p.onFile(), []byte(time.Now().Format(time.DateOnly)+"\n"), 0o644)
		}
	}
	return w.end(p, err, false)
}

// noLinks refuses to work when a folder or file of the pack is a link, because
// what setup writes and --remove deletes would then belong to somebody else.
// notALink looks at the folder of the server, and knows how to stop one there.
func (p *pack) noLinks() error {
	folders := filepath.Dir(p.state())
	for _, path := range []string{filepath.Dir(folders), folders, p.state(), p.onFile(), filepath.Dir(p.dir()), p.dir()} {
		if isLink(path) {
			return advise("%s is a link. Setup changes only the pack's own folder, so nothing was done behind the link. Put a real file or folder there and try again", filepath.ToSlash(path))
		}
	}
	return nil
}

// isLink reports whether path is a symbolic link, or a junction of Windows.
func isLink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0
}

// end says how a walk ended and returns the error for the exit code.
func (w *walk) end(p *pack, err error, remove bool) error {
	command := p.setupCommand()
	if remove {
		command += " --remove"
	}
	switch {
	case errors.Is(err, errStopped) && remove:
		w.say("\nStopped. Nothing was removed.")
		return nil
	case errors.Is(err, errStopped) && !w.did:
		w.say("\nStopped. Nothing was done. To begin again: %s", command)
		return nil
	case errors.Is(err, errStopped):
		w.say("\nStopped. What earlier steps did stays. To go on later: %s", command)
		w.say("To undo it: %s --remove", command)
		return nil
	case errors.Is(err, errNoAnswer):
		return errors.New("the answer cannot be read, so this step was not done")
	case errors.As(err, &advice{}):
		return err
	case err != nil && remove:
		return fmt.Errorf("%w\nNot everything was removed. To try again: %s", err, command)
	case err != nil:
		return fmt.Errorf("%w\nThe steps after it were not done. To try again: %s", err, command)
	case !remove:
		w.say("\nThe pack %s is on. Start with: go run ./cmd/golings watch %s", p.name, p.name)
	}
	return nil
}

// isTerminal reports whether somebody can answer. The null device looks like a
// terminal to Go.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, null)
}

// walk asks the questions of a setup.
type walk struct {
	out     io.Writer
	in      *bufio.Reader
	pending chan answer // a line that somebody is still typing
	live    *listener   // set when lines count only after the question, see keyboard
	number  int
	of      int
	did     bool // a step has changed something
}

type answer struct {
	text string
	err  error
}

func newWalk(in io.Reader, out io.Writer) *walk {
	return &walk{out: out, in: bufio.NewReader(in)}
}

func (w *walk) say(format string, args ...any) { fmt.Fprintf(w.out, format+"\n", args...) }

// listener reads all the time and drops what nobody has asked for. Otherwise an
// Enter from an hour ago would answer the next question before it can be read.
type listener struct {
	sync.Mutex
	waiting chan<- answer
	ended   error
}

func (l *listener) run(in *bufio.Reader) {
	for {
		text, err := in.ReadString('\n')
		l.Lock()
		if l.waiting != nil {
			l.waiting <- answer{text, err}
			l.waiting = nil
		}
		l.ended = err
		l.Unlock()
		if err != nil {
			return
		}
	}
}

// next sends the first line that comes from now on to the channel.
func (l *listener) next(to chan<- answer) {
	l.Lock()
	defer l.Unlock()
	if l.ended != nil {
		to <- answer{err: l.ended}
		return
	}
	l.waiting = to
}

// keyboard is the learner at the terminal, for watch.
var keyboard = sync.OnceValue(func() *walk { return newLiveWalk(os.Stdin, os.Stdout) })

func newLiveWalk(in io.Reader, out io.Writer) *walk {
	w := newWalk(in, out)
	w.live = &listener{}
	go w.live.run(w.in)
	return w
}

// ask returns the next line. Ctrl+C is an answer too: stop.
func (w *walk) ask(ctx context.Context, question string) (string, error) {
	fmt.Fprint(w.out, question)
	if w.pending == nil {
		// Reading does not end when ctx does, so it has a goroutine of its own.
		w.pending = make(chan answer, 1)
		if w.live != nil {
			w.live.next(w.pending)
		} else {
			go func(to chan<- answer) {
				text, err := w.in.ReadString('\n')
				to <- answer{text, err}
			}(w.pending)
		}
	}
	select {
	case a := <-w.pending:
		w.pending = nil
		if ctx.Err() != nil {
			return "", errStopped
		}
		if a.err != nil {
			w.say("")
			return "", errNoAnswer
		}
		return strings.ToLower(strings.TrimSpace(a.text)), nil
	case <-ctx.Done():
		w.say("")
		return "", errStopped
	}
}

// yes asks until the answer is yes or no. No is errStopped.
func (w *walk) yes(ctx context.Context, question string) error {
	for {
		a, err := w.ask(ctx, question+" yes or no: ")
		if err != nil {
			return err
		}
		switch a {
		case "yes", "y":
			return nil
		case "no", "n":
			return errStopped
		}
		w.say("  Please type yes or no.")
	}
}

// step is one step of a setup. check looks whether it is done already and says
// what it found. do runs after a yes, and check has to agree afterwards.
type step struct {
	title   string
	why     string
	check   func() (found string, ok bool)
	deletes string // what goes first, if anything
	first   string // what golings does before the command, which needs it
	command string
	do      func(ctx context.Context) error
}

func (w *walk) heading(title, why string) {
	w.number++
	w.say("\nStep %d of %d: %s", w.number, w.of, title)
	w.say("  Why:     %s", strings.ReplaceAll(why, "\n", "\n           "))
}

func (w *walk) step(ctx context.Context, s step) error {
	w.heading(s.title, s.why)
	found, ok := s.check()
	w.say("  Check:   %s", found)
	if ok {
		return nil
	}
	if s.deletes != "" {
		w.say("  Delete:  %s", s.deletes)
	}
	if s.first != "" {
		w.say("  First:   %s", s.first)
	}
	w.say("  Command: %s", strings.ReplaceAll(s.command, "\n", "\n           "))
	if err := w.yes(ctx, "  Do this now?"); err != nil {
		return err
	}
	w.did = true
	if err := s.do(ctx); err != nil {
		if ctx.Err() != nil {
			return errStopped
		}
		if errors.Is(err, errPortTaken) {
			return err
		}
		return fmt.Errorf("step %d, %s: %w", w.number, s.title, err)
	}
	if ctx.Err() != nil {
		return errStopped
	}
	if found, ok = s.check(); !ok {
		return fmt.Errorf("step %d, %s: the command ran, and still: %s", w.number, s.title, found)
	}
	w.say("  Done:    %s", found)
	return nil
}
