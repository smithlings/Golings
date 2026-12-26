package splitthechange

import (
	"fmt"
	"strings"
	"testing"
)

// turns says who washes up on which day.
var turns = map[string]string{"1": "Ana", "2": "Ben", "4": "Emre", "5": "Ana"}

// wrongTurn returns what is wrong with the turns that program prints, or "".
func wrongTurn(h *history, program string) string {
	for _, day := range []string{"1", "2", "4", "5"} {
		if got := h.output(program, day); got != turns[day] {
			return fmt.Sprintf("`go run . %s` prints %q, want %q", day, got, turns[day])
		}
	}
	return ""
}

// startOver is the way out when a commit is wrong, and not only missing.
const startOver = "A later commit does not change an earlier one, so start over. \"Everything went wrong\" in the README of this chapter says how"

func TestSplitTheChange(t *testing.T) {
	h := openResult(t)
	h.checkOld("main")
	added := h.commits(h.tip, "--not", "refs/course/main")
	if len(added) == 0 {
		t.Fatalf("result.bundle has the old commits and no new one. Changes in the files are not in it until you commit them. %s", handIn)
	}
	spoiled := false // a commit is wrong, and no later one can change that

	first := map[string]commit{}
	for _, c := range h.commits("refs/course/main") {
		first[c.subject] = c
	}
	for _, c := range added {
		if c.subject == "" {
			t.Errorf("the commit %v has no message", c)
			spoiled = true
		} else if other, ok := first[c.subject]; ok {
			t.Errorf("the commits %v and %v have the same first line", other, c)
			spoiled = true
		}
		first[c.subject] = c
	}

	var states []string // what each new commit has, for a reader
	alone, tangled, debug := false, false, false
	for _, c := range added {
		program, err := h.build(c)
		if file := h.holds("DEBUG"); file != "" {
			t.Errorf("the commit %v has the DEBUG line in %s", c, file)
			debug = true
			continue
		}
		if err != nil {
			t.Error(err)
			states = append(states, fmt.Sprintf("%v does not build", c))
			spoiled = true
			continue
		}
		wrong, week := wrongTurn(h, program), h.holds("week")
		tangled = tangled || week != ""
		switch {
		case wrong != "" && week != "":
			states = append(states, fmt.Sprintf("%v has a part of -week, in %s, and not the repair: %s", c, week, wrong))
		case wrong != "":
			states = append(states, fmt.Sprintf("%v does not have the repair: %s", c, wrong))
		case week != "":
			states = append(states, fmt.Sprintf("%v has the repair, but also a part of -week, in %s", c, week))
		default:
			alone = true
		}
	}
	if debug {
		t.Fatal(startOver) // its output hides what else the commit does
	}
	if !alone {
		t.Errorf("no commit has the repair without -week. Your commits, oldest first:\n%s", strings.Join(states, "\n"))
		if !spoiled && !tangled {
			t.Fatal(handIn)
		}
		spoiled = true
	}
	if spoiled {
		t.Fatal(startOver)
	}

	last := h.commits("-1", h.tip)[0]
	program, err := h.build(last)
	if err != nil {
		t.Fatal(err)
	}
	if wrong := wrongTurn(h, program); wrong != "" {
		t.Errorf("in your last commit, %v, %s", last, wrong)
	}
	for _, week := range []struct{ first, want string }{
		{"1", "Ana Ben Caro Emre Ana Ben Caro"},
		{"3", "Caro Emre Ana Ben Caro Emre Ana"},
	} {
		if got := h.output(program, "-week", week.first); got != week.want {
			t.Errorf("in your last commit, %v, `go run . -week %s` prints %q, want %q", last, week.first, got, week.want)
		}
	}
	if t.Failed() {
		t.Fatal("did you commit the rest too, and hand in again after it? The bundle does not follow your clone")
	}
}
