package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The pack tracing needs only Go modules. Its spans stay in memory, so there is
// no server to start and none to stop.
var tracingPack = &pack{
	name:     "tracing",
	teaches:  "following one request through two services with OpenTelemetry: spans, errors, the header that connects them, and what never belongs in them",
	needs:    "only Go modules, no service. About 50 MB of disk",
	download: "about 8 MB",
}

// deployPack needs nothing but Go. Its setup only shows that the exercises can run.
var deployPack = &pack{
	name:     "deploy",
	teaches:  "what a program needs before somebody else runs it: settings and secrets from outside, telling whether it is ready, stopping without losing work",
	needs:    "nothing but Go. Docker only if you want to try the Dockerfile in its README",
	download: "nothing",
}

func init() {
	usesModules(deployPack, "", "")
	usesModules(tracingPack, "the OpenTelemetry modules",
		"The exercises use OpenTelemetry for Go, its API and its SDK. They go into the module\ncache of Go.")
}

// usesModules gives p the setup of a pack that has no service. Without a title, the
// pack has no modules either, and there is no step for them.
func usesModules(p *pack, title, why string) {
	p.onlyTest = title == ""
	p.setup = func(ctx context.Context, w *walk) error {
		w.of = 1
		if title != "" {
			w.of = 2
			if err := p.downloadStep(ctx, w, title, why); err != nil {
				return err
			}
		}
		w.heading("a real test", "A small program uses what the exercises need. It installs nothing, so there is no question.")
		args := []string{"-C", p.dir(), "run", "./internal/try"}
		w.say("  Command: %s", line("go", args...))
		out, err := command(ctx, "go", args...)
		if ctx.Err() != nil {
			return errStopped
		}
		if err != nil {
			return fmt.Errorf("the test failed: %w", err)
		}
		w.say("  Done:    %s", strings.TrimSpace(out))
		return nil
	}
	p.remove = func(ctx context.Context, w *walk) error {
		if !p.on() {
			w.say("There is nothing to remove: the pack %s is not set up.", p.name)
			return nil
		}
		w.say("Removing the extra pack %s\n", p.name)
		w.say("This switches the pack off. Nothing runs, so nothing has to be stopped.")
		w.say("  Delete:  %s", filepath.ToSlash(p.onFile()))
		w.say("It leaves these alone:")
		if title != "" {
			w.say("  - the Go modules in the module cache, because other programs may use them")
		}
		w.say("  - your code in extras/%s/exercises and your progress in %s", p.name, filepath.ToSlash(p.state()))
		if err := w.yes(ctx, "Do this now?"); err != nil {
			return err
		}
		if err := p.noLinks(); err != nil {
			return err
		}
		if err := os.Remove(p.onFile()); err != nil {
			return err
		}
		// These two go only when they are empty.
		os.Remove(p.state())
		os.Remove(filepath.Dir(p.state()))
		w.say("\nDone. The pack %s is off.", p.name)
		return nil
	}
	there := false // looking takes a moment, and modules do not go away by themselves
	p.missing = func() string {
		if title == "" {
			return ""
		}
		dir := p.dir()
		if current == p {
			dir = "."
		}
		if there = there || p.hasModules(context.Background(), dir); there {
			return ""
		}
		return "the Go modules of this pack, which are not downloaded. Set it up with: " + p.setupCommand()
	}
}

// hasModules reports whether every module of the pack in dir is in the module cache.
func (p *pack) hasModules(ctx context.Context, dir string) bool {
	_, err := commandWith(ctx, []string{"GOPROXY=off", "GOFLAGS=-mod=mod"}, "go", "-C", dir, "mod", "download")
	return err == nil
}

// downloadStep is the step of a setup that fetches the Go modules of the pack.
func (p *pack) downloadStep(ctx context.Context, w *walk, title, why string) error {
	args := []string{"-C", p.dir(), "mod", "download"}
	return w.step(ctx, step{
		title: title,
		why:   why,
		check: func() (string, bool) {
			if !p.hasModules(ctx, p.dir()) {
				return "not in the module cache", false
			}
			return "in the module cache", true
		},
		command: line("go", args...),
		do:      func(ctx context.Context) error { _, err := command(ctx, "go", args...); return err },
	})
}
