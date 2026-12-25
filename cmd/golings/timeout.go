package main

import (
	"fmt"
	"regexp"
	"strings"
)

// stoppedByGo is where the trace begins. The second form comes when the code keeps
// even the timer of the tests from running, such as a loop in init.
var stoppedByGo = regexp.MustCompile(`panic: test timed out after|SIGQUIT: quit\n(?s:.*)\*\*\* Test killed with quit: ran too long`)

var runningTest = regexp.MustCompile(`(?m)^\t+(Test\S+|Example\S+|Benchmark\S+|Fuzz\S+) \(`)

// timeoutReport replaces what go prints when it stops a test, a trace of every
// goroutine that looks like a crash. What the tests said before stays, and our
// explanation comes last. dir is the folder of the exercise, with slashes.
func timeoutReport(output, dir string) string {
	said, trace := output, ""
	if at := stoppedByGo.FindStringIndex(output); at != nil {
		said, trace = output[:at[0]], output[at[0]:]
	}
	said, _, _ = strings.Cut(trimRaces(said), "\n=== ")
	var b strings.Builder
	if said = strings.TrimSpace(said); said != "" {
		fmt.Fprintf(&b, "%s\n\n", said)
	}
	fmt.Fprintf(&b, "The tests did not finish within %s and were stopped.", testTimeout())
	if m := runningTest.FindStringSubmatch(trace); m != nil {
		fmt.Fprintf(&b, " This one was running: %s.", m[1])
	}
	// The first place in the learner's own code is where it loops or waits.
	place := regexp.MustCompile(regexp.QuoteMeta(dir) + `/[^\s/]+\.go:\d+`)
	for _, p := range place.FindAllString(strings.ReplaceAll(trace, "\\", "/"), -1) {
		if !strings.Contains(p, "_test.go") {
			fmt.Fprintf(&b, "\nYour code was at %s.", p)
			break
		}
	}
	b.WriteString("\nLook for a loop that never ends, a deadlock, or a goroutine that never returns.\n")
	b.WriteString("If the computer is only slow, set GOLINGS_TIMEOUT, for example to 5m.")
	return b.String()
}
