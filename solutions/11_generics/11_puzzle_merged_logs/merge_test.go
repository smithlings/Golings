package mergedlogs

import (
	"errors"
	"fmt"
	"io"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

var morning = time.Date(2026, 5, 4, 8, 0, 0, 0, time.UTC)

// shop has the logs, and notes what the loop has got.
type shop struct {
	logs []*program
	when string // "before the loop had started", "after the loop had ended", or "" during the loop
}

// program is one log. It complains when somebody asks too early.
type program struct {
	shop  *shop
	name  string // A for the first log
	lines []Line
	asked int   // how many lines Next has returned
	got   int   // how many of them the loop is done with
	end   error // what Next returns after the last line
	bad   error // the first time that somebody asked too early or too late
}

func (p *program) Next() (Line, error) {
	var bad error
	if p.shop.when != "" {
		bad = fmt.Errorf("log %s was asked %s", p.name, p.shop.when)
	} else if p.asked > p.got {
		bad = fmt.Errorf("log %s was asked for line %d, and the loop is not done with its line %d", p.name, p.asked+1, p.asked)
	}
	if bad != nil {
		if p.bad == nil {
			p.bad = bad
		}
		return Line{}, bad
	}
	if p.asked == len(p.lines) {
		return Line{}, p.end
	}
	p.asked++
	return p.lines[p.asked-1], nil
}

// open makes a log of each text. "5 9" is a log with a line at second 5 and one at 9. The
// first log is A, and the texts of its lines are "A5" and "A9". "?" is a line without a time.
func open(texts ...string) *shop {
	s := &shop{}
	for i, text := range texts {
		p := &program{shop: s, name: string(rune('A' + i)), end: io.EOF}
		for _, word := range strings.Fields(text) {
			if word == "?" {
				p.lines = append(p.lines, Line{Text: p.name + word})
				continue
			}
			second, err := time.ParseDuration(strings.TrimRight(word, "abc") + "s")
			if err != nil {
				panic(err)
			}
			p.lines = append(p.lines, Line{morning.Add(second), p.name + word})
		}
		s.logs = append(s.logs, p)
	}
	return s
}

// read ranges over Merge and stops after most lines, if most is above 0.
func (s *shop) read(t *testing.T, most int) (texts []string, errs []error) {
	t.Helper()
	logs := make([]Log, len(s.logs))
	for i, p := range s.logs {
		logs[i] = p
	}
	before := slices.Clone(logs)
	s.when = "before the loop had started"
	merged := Merge(logs)
	s.when = ""
	for line, err := range merged {
		if len(errs) > 0 {
			t.Fatalf("after the error %q the loop got another line %q, error %v", errs[0], line.Text, err)
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		texts = append(texts, line.Text)
		if len(texts) == most {
			s.when = "after the loop had ended"
			break
		}
		for _, p := range s.logs {
			if p.asked > 0 && p.lines[p.asked-1] == line {
				p.got = p.asked
			}
		}
	}
	for _, p := range s.logs {
		if p.bad != nil {
			t.Fatalf("got %q, and then %v", texts, p.bad)
		}
	}
	if !slices.Equal(logs, before) {
		t.Error("after the loop, the slice logs is not as it was")
	}
	return texts, errs
}

func check(t *testing.T, want string, texts ...string) {
	t.Helper()
	got, errs := open(texts...).read(t, 0)
	if len(errs) > 0 {
		t.Errorf("logs %q: the loop got the error %v", texts, errs[0])
	} else if strings.Join(got, " ") != want {
		t.Errorf("logs %q: the loop got %q, want %q", texts, got, strings.Fields(want))
	}
}

func TestOneLog(t *testing.T) { check(t, "A5 A9", "5 9") }

func TestTwoLogs(t *testing.T) {
	check(t, "A1 B2 A3 B4", "1 3", "2 4")
	check(t, "B1 B2 A3 A4", "3 4", "1 2")
}

func TestSomeEndEarly(t *testing.T) {
	check(t, "")
	check(t, "", "", "")
	check(t, "B1 C2 B5 C6 C7", "", "1 5", "2 6 7")
}

func TestManyLogs(t *testing.T) {
	check(t, "C1 B2 A3 C4 B5 A6", "3 6", "2 5", "1 4")
	var texts []string
	var want []string
	for i := range 10 {
		texts = append(texts, fmt.Sprintf("%d %d %d", i*7%10, 10+i*3%10, 20+i))
	}
	for second := range 30 {
		for i, text := range texts {
			if slices.Contains(strings.Fields(text), fmt.Sprint(second)) {
				want = append(want, fmt.Sprintf("%c%d", 'A'+i, second))
			}
		}
	}
	check(t, strings.Join(want, " "), texts...)
}

func TestSameTime(t *testing.T) {
	check(t, "C4 A5a A5b B5a C5a C5b B6", "5a 5b", "5a 6", "4 5a 5b")
}

func TestAnyTime(t *testing.T) {
	check(t, "B0.2 A0.8 B1.000000001 A1.000000002", "0.8 1.000000002", "0.2 1.000000001")
	check(t, "A? B? B3 A5", "? 5", "? 3")

	s := open("1 5", "3")
	for i, line := range s.logs[0].lines {
		s.logs[0].lines[i].At = line.At.In(time.FixedZone("Helsinki", 3*60*60))
	}
	if got, _ := s.read(t, 0); strings.Join(got, " ") != "A1 B3 A5" {
		t.Errorf("log A comes from Helsinki, where the clocks show 3 hours more: the loop got %q, want A1 B3 A5", got)
	}
}

func TestEmptyLine(t *testing.T) {
	s := open("? 5", "3")
	s.logs[0].lines[0].Text = ""
	if got, _ := s.read(t, 0); !slices.Equal(got, []string{"", "B3", "A5"}) {
		t.Errorf("log A starts with a line without time and text: the loop got %q, want all three lines", got)
	}
}

func TestBreak(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("the loop broke, and Merge went on: %v", r)
		}
	}()
	running := runtime.NumGoroutine()
	for most := 1; most <= 6; most++ {
		got, errs := open("1 3 5", "2 4 6").read(t, most)
		if want := []string{"A1", "B2", "A3", "B4", "A5", "B6"}[:most]; len(errs) > 0 || !slices.Equal(got, want) {
			t.Errorf("a loop that breaks after %d lines got %q, errors %v; want %q", most, got, errs, want)
		}
	}
	for wait := 0; runtime.NumGoroutine() > running; wait++ {
		if wait == 100 {
			t.Fatalf("six loops broke, and %d goroutines are left behind", runtime.NumGoroutine()-running)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestLogFails(t *testing.T) {
	s := open("1 4 7", "2 3", "5 6")
	s.logs[1].end = io.ErrUnexpectedEOF
	got, errs := s.read(t, 0)
	if len(errs) != 1 || !errors.Is(errs[0], io.ErrUnexpectedEOF) {
		t.Fatalf("log B fails after its line 3: the loop got the errors %v, want %q once", errs, io.ErrUnexpectedEOF)
	}
	if !strings.Contains(errs[0].Error(), "2") {
		t.Errorf("log B fails: the error is %q, want one that says that it was number 2", errs[0])
	}
	if strings.Join(got, " ") != "A1 B2 B3" {
		t.Errorf("log B fails after its line 3: the loop got %q, want the lines before that: A1 B2 B3", got)
	}

	s = open("1", "2")
	s.logs[1].lines, s.logs[1].end = nil, io.ErrUnexpectedEOF
	if got, errs := s.read(t, 0); len(got) > 0 || len(errs) != 1 {
		t.Errorf("log B fails before its first line: the loop got %q and the errors %v, want only one error", got, errs)
	}
}
