package judgement

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/smithlings/golings/internal/predict"
)

// The parsers skip what they cannot read, so that a learner is never stopped by
// a typo of the author. Unreadable finds those places for verify judgement.

type bodyLine struct {
	n    int
	text string
	code bool // a fence, or a line inside one
}

type strictSection struct {
	heading string
	n       int
	body    []bodyLine
}

var (
	oddHeading   = regexp.MustCompile(`^ {0,3}(?:##|# )`)
	keyField     = regexp.MustCompile(`^([a-z]+): *(.*)$`)
	looseField   = regexp.MustCompile(`(?i)^\s*(?:kind|also|cue|verdict|cost|moves|sure)\s*:`)
	firstField   = regexp.MustCompile(`^(?:[A-Za-z]+:(?:\s|$)|(?:kind|also|cue|verdict|cost|moves|sure)\b)`)
	cueID        = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	moveLetter   = regexp.MustCompile(`^[a-z]$`)
	caseNumber   = regexp.MustCompile(`^[1-9]\d*$`)
	causeHeading = regexp.MustCompile(`^cause [1-9]$`)
	moveHeading  = regexp.MustCompile(`^Move [1-5]$`)
)

type strict struct {
	file string
	out  []string
}

func (s *strict) addf(n int, format string, args ...any) {
	s.out = append(s.out, fmt.Sprintf("%s:%d: %s", s.file, n, fmt.Sprintf(format, args...)))
}

// sections splits doc as predict.ParseFenced does and keeps the line numbers.
func (s *strict) sections(doc string) []strictSection {
	var out []strictSection
	fence, title, n := 0, false, 0
	for line := range strings.Lines(doc) {
		n++
		line = strings.TrimRight(line, "\r\n")
		mark := strings.HasPrefix(strings.TrimSpace(line), "```")
		code := mark || fence > 0
		if mark {
			if fence > 0 {
				fence = 0
			} else {
				fence = n
			}
		}
		if q, ok := strings.CutPrefix(line, "## "); ok && !code {
			q = strings.TrimSpace(q)
			if slices.ContainsFunc(out, func(o strictSection) bool { return o.heading == q }) {
				s.addf(n, "the heading %q is there twice", q)
			}
			out = append(out, strictSection{heading: q, n: n})
			continue
		}
		if !code && oddHeading.MatchString(line) {
			if !title && len(out) == 0 && strings.HasPrefix(line, "# ") {
				title = true
				continue
			}
			s.addf(n, "%q is not read as a heading, which starts with \"## \"", line)
		}
		if len(out) > 0 {
			last := &out[len(out)-1]
			last.body = append(last.body, bodyLine{n, line, code})
		}
	}
	if fence > 0 {
		s.addf(fence, "this ``` fence is not closed, so no heading below it is read")
	}
	return out
}

// UnreadableKey returns every place in the KEY.md of a TRIAGE.md, REVIEW.md or
// FIRST.md, named by kind, that the parsers skip or misread.
func UnreadableKey(doc, kind string) []string {
	s := &strict{file: "KEY.md"}
	for _, sec := range s.sections(doc) {
		fields, verdicts := []string{"verdict", "cue"}, Verdicts
		switch h := sec.heading; {
		case kind == "REVIEW.md":
			fields = []string{"kind", "also", "cue"}
			if !findingHeading.MatchString(h) {
				s.addf(sec.n, "the heading %q is not file:line or file:line-line", h)
			}
		case kind == "TRIAGE.md":
			if !caseNumber.MatchString(h) {
				s.addf(sec.n, "the heading %q is not a case number", h)
			}
		case causeHeading.MatchString(h):
			fields, verdicts = []string{"verdict"}, []string{"right", "wrong"}
		case h == "order":
			fields = []string{"moves", "cue"}
		default:
			fields = []string{"cost"}
			if !moveLetter.MatchString(h) {
				s.addf(sec.n, "the heading %q is not a check letter, \"cause N\" or \"order\"", h)
			}
		}
		s.fields(sec, fields, verdicts)
	}
	return s.out
}

func (s *strict) fields(sec strictSection, names, verdicts []string) {
	body := sec.body
	for len(body) > 0 && strings.TrimSpace(body[0].text) == "" {
		body = body[1:]
	}
	seen := map[string]bool{}
	for len(body) > 0 && !body[0].code {
		l := body[0]
		m := keyField.FindStringSubmatch(l.text)
		if m == nil || !slices.Contains(names, m[1]) {
			break
		}
		body = body[1:]
		name, value := m[1], strings.TrimSpace(m[2])
		if seen[name] {
			s.addf(l.n, "%s is there twice", name)
		}
		seen[name] = true
		if value == "" {
			s.addf(l.n, "%s is empty", name)
			continue
		}
		switch name {
		case "also":
			_, bad := parseAlso(value, "")
			for _, part := range bad {
				s.addf(l.n, "also has %q, want lines such as 50, 61-63, other.go:31-32", part)
			}
		case "moves":
			for part := range strings.SplitSeq(value, ",") {
				if part = strings.TrimSpace(part); !moveLetter.MatchString(part) {
					s.addf(l.n, "moves has %q, want check letters such as b, d", part)
				}
			}
		case "kind":
			if !slices.Contains([]string{"problem", "extra", "fine", "style"}, value) {
				s.addf(l.n, "kind is %q, want problem, extra, fine or style", value)
			}
		case "verdict":
			if !slices.Contains(verdicts, value) {
				s.addf(l.n, "verdict is %q, want %s", value, orList(verdicts))
			}
		case "cue":
			if !cueID.MatchString(value) {
				s.addf(l.n, "cue is %q, want one cue such as weak-test", value)
			}
		}
	}
	for _, name := range []string{"kind", "verdict"} {
		if slices.Contains(names, name) && !seen[name] {
			s.addf(sec.n, "there is no %s below %q", name, sec.heading)
		}
	}
	first := true
	for _, l := range body {
		if strings.TrimSpace(l.text) == "" {
			continue
		}
		if !l.code && (looseField.MatchString(l.text) || first && firstField.MatchString(l.text)) {
			s.addf(l.n, "%q is read as text. The fields here are %s, right below the heading", l.text, strings.Join(names, ", "))
			continue // more of them may follow
		}
		first = false
	}
}

func orList(words []string) string {
	last := len(words) - 1
	return strings.Join(words[:last], ", ") + " or " + words[last]
}

// UnreadableDoc returns every place in a TRIAGE.md, REVIEW.md or FIRST.md,
// named by kind, that the parsers skip. A drill has no answer lines.
func UnreadableDoc(doc, kind string, drill bool) []string {
	s := &strict{file: kind}
	secs := s.sections(doc)
	needed := map[string][]string{
		"REVIEW.md": {YourComments, NextTime, predict.Submit},
		"FIRST.md":  {"Move 1", "Move 2", "Move 3", "Move 4", "Move 5", "Cause", NextTime},
	}[kind]
	for _, sec := range secs {
		h := sec.heading
		var labels []string
		switch {
		case h == NextTime:
		case kind == "TRIAGE.md" && caseHeading.MatchString(h):
			if !drill {
				labels = []string{"Verdict", "Why", "Sure"}
			}
		case kind == "FIRST.md" && moveHeading.MatchString(h):
			labels = []string{"Expect", "Check"}
		case kind == "FIRST.md" && h == "Cause":
			labels = []string{"Cause"}
		case kind == "TRIAGE.md":
			s.addf(sec.n, "the heading %q is not a case, such as \"1. A title\"", h)
		case !slices.Contains(needed, h):
			s.addf(sec.n, "the heading %q is not one of %s", h, strings.Join(needed, ", "))
		}
		for _, label := range labels {
			if !slices.ContainsFunc(sec.body, func(l bodyLine) bool { return !l.code && strings.HasPrefix(l.text, label+":") }) {
				s.addf(sec.n, "there is no line \"%s:\" below %q", label, h)
			}
		}
	}
	for _, h := range needed {
		if !slices.ContainsFunc(secs, func(sec strictSection) bool { return sec.heading == h }) {
			s.out = append(s.out, fmt.Sprintf("%s: the heading %q is missing", kind, h))
		}
	}
	return s.out
}
