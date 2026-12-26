package judgement

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/smithlings/golings/internal/linediff"
	"github.com/smithlings/golings/internal/predict"
)

// YourComments is the section of a REVIEW.md that holds the review.
const YourComments = "Your comments"

// Comment is one line of a learner's review.
type Comment struct {
	File string
	Line int
	Text string
}

var commentLine = regexp.MustCompile("^[-*]?\\s*`?([^\\s:`]+):(\\d+)(?:-\\d+)?`?:?\\s+(\\S.*)$")

// ParseComments reads the comments in doc. Lines that are not in the form
// "file:line sentence" (a range counts as its first line) are returned in bad, so a typo is not scored as a miss.
func ParseComments(doc string) (comments []Comment, bad []string) {
	for _, s := range predict.ParseFenced(doc) {
		if s.Question != YourComments {
			continue
		}
		for line := range strings.Lines(s.Answer) {
			if line = strings.TrimSpace(line); line == "" {
				continue
			}
			m := commentLine.FindStringSubmatch(line)
			if m == nil {
				bad = append(bad, line)
				continue
			}
			n, _ := strconv.Atoi(m[2])
			comments = append(comments, Comment{File: m[1], Line: n, Text: m[3]})
		}
	}
	return comments, bad
}

// Finding is one entry in the key of a review.
type Finding struct {
	File     string
	From, To int
	Also     []Place // more lines where a comment counts, in any file of the change
	Kind     string  // problem, fine, style, or extra for a fair remark that is not planted
	Cue      string
	Text     string
}

// Place is one line of a file.
type Place struct {
	File string
	Line int
}

// Where is the heading of the entry in KEY.md.
func (f Finding) Where() string { return span(f.File, f.From, f.To) }

// Covers is Where together with the lines below also that touch it, so that
// feedback shows the learner the whole range.
func (f Finding) Covers() string {
	from, to := f.From, f.To
	for slices.Contains(f.Also, Place{f.File, from - 1}) {
		from--
	}
	for slices.Contains(f.Also, Place{f.File, to + 1}) {
		to++
	}
	return span(f.File, from, to)
}

func span(file string, from, to int) string {
	if from == to {
		return fmt.Sprintf("%s:%d", file, from)
	}
	return fmt.Sprintf("%s:%d-%d", file, from, to)
}

// places returns every line the entry names, in its range and below also.
func (f Finding) places() []Place {
	out := slices.Clone(f.Also)
	for n := f.From; n <= f.To; n++ {
		out = append(out, Place{f.File, n})
	}
	slices.SortFunc(out, func(a, b Place) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
	return slices.Compact(out)
}

// lists reports whether the entry names the line, in its range or below also.
func (f Finding) lists(file string, line int) bool {
	return f.File == file && line >= f.From && line <= f.To || slices.Contains(f.Also, Place{file, line})
}

var (
	findingHeading = regexp.MustCompile(`^(\S+):(\d+)(?:-(\d+))?$`)
	alsoPart       = regexp.MustCompile(`^(?:([^\s:]+):)?(\d+)(?:-(\d+))?$`)
)

// parseAlso reads "50, 61-63, other.go:31-32". A part without a file is in file.
// The parts that it cannot read are returned in bad, for verify judgement.
func parseAlso(also, file string) (places []Place, bad []string) {
	if strings.TrimSpace(also) == "" {
		return nil, nil
	}
	for part := range strings.SplitSeq(also, ",") {
		part = strings.TrimSpace(part)
		m := alsoPart.FindStringSubmatch(part)
		if m == nil {
			bad = append(bad, part)
			continue
		}
		from, _ := strconv.Atoi(m[2])
		to := from
		if m[3] != "" {
			to, _ = strconv.Atoi(m[3])
		}
		if to < from {
			bad = append(bad, part)
			continue
		}
		for n := from; n <= to; n++ {
			places = append(places, Place{cmp.Or(m[1], file), n})
		}
	}
	return places, bad
}

// ParseReviewKey reads the "## file:from-to" sections of a KEY.md.
func ParseReviewKey(doc string) []Finding {
	var out []Finding
	for _, s := range predict.ParseFenced(doc) {
		m := findingHeading.FindStringSubmatch(s.Question)
		if m == nil {
			continue
		}
		meta, text := splitMeta(s.Answer)
		f := Finding{File: m[1], Kind: meta["kind"], Cue: meta["cue"], Text: text}
		f.From, _ = strconv.Atoi(m[2])
		if f.To = f.From; m[3] != "" {
			f.To, _ = strconv.Atoi(m[3])
		}
		f.Also, _ = parseAlso(meta["also"], f.File)
		out = append(out, f)
	}
	return out
}

// Hit is a comment on an entry of the key.
type Hit struct {
	Comment
	Problems int // how many problems list the line; above 1 nobody knows which was meant
}

// Shared is the note below a comment on a line of several problems, or "".
func (h Hit) Shared() string {
	switch {
	case h.Problems < 2:
		return ""
	case h.Problems == 2:
		return "this line belongs to two problems; check that your comment names both"
	}
	return fmt.Sprintf("this line belongs to %d problems; check that your comment names them all", h.Problems)
}

// Unsure reports whether every hit is on a line shared with another problem.
func Unsure(hits []Hit) bool {
	return len(hits) > 0 && !slices.ContainsFunc(hits, func(h Hit) bool { return h.Problems < 2 })
}

// Score is what a review found.
type Score struct {
	Hits     map[int][]Hit // comments per index into the key
	Found    map[int]bool  // the problems that count as found, per index into the key
	Unlisted []Comment     // comments on lines the key says nothing about
}

// Grade matches comments with the key. A comment inside a range belongs to
// that entry, so a false alarm next to a problem is not a find. On a line of
// several problems it hits each of them and counts for one, because nobody knows
// which ones it names. A comment that hits no range may still find something one
// line away, but never counts as a false alarm there.
func Grade(comments []Comment, key []Finding) Score {
	s := Score{Hits: map[int][]Hit{}, Found: map[int]bool{}}
	type choice struct {
		Comment
		problems []int
	}
	var shared []choice
	for _, c := range comments {
		i := match(c, key, 0)
		if i < 0 {
			i = match(c, key, 1)
		}
		if i < 0 {
			s.Unlisted = append(s.Unlisted, c)
			continue
		}
		same := []int{i}
		for j, f := range key {
			if j != i && key[i].Kind == "problem" && f.Kind == "problem" && key[i].lists(c.File, c.Line) && f.lists(c.File, c.Line) {
				same = append(same, j)
			}
		}
		for _, j := range same {
			s.Hits[j] = append(s.Hits[j], Hit{Comment: c, Problems: len(same)})
		}
		if len(same) > 1 {
			shared = append(shared, choice{c, same})
		} else if key[i].Kind == "problem" {
			s.Found[i] = true
		}
	}
	// A comment on a shared line counts for a problem that is not found yet, if
	// possible one with the line in its heading.
	for _, c := range shared {
		open := slices.DeleteFunc(c.problems, func(j int) bool { return s.Found[j] })
		if len(open) == 0 {
			continue
		}
		own := slices.IndexFunc(open, func(j int) bool {
			return c.File == key[j].File && c.Line >= key[j].From && c.Line <= key[j].To
		})
		s.Found[open[max(own, 0)]] = true
	}
	return s
}

func match(c Comment, key []Finding, slack int) int {
	rank := map[string]int{"problem": 0, "extra": 1, "fine": 2, "style": 3}
	best := -1
	for i, f := range key {
		inside := c.File == f.File && c.Line >= f.From-slack && c.Line <= f.To+slack || f.lists(c.File, c.Line)
		harmless := f.Kind == "fine" || f.Kind == "style"
		if !inside || slack > 0 && harmless {
			continue
		}
		if best < 0 || rank[f.Kind] < rank[key[best].Kind] {
			best = i
		}
	}
	return best
}

// Clashes returns the lines that a problem shares with a fine entry. A false
// alarm there would count as a find.
func Clashes(key []Finding) []string {
	var out []string
	for _, p := range key {
		for _, f := range key {
			if p.Kind != "problem" || f.Kind != "fine" {
				continue
			}
			for _, at := range f.places() {
				if p.lists(at.File, at.Line) {
					out = append(out, fmt.Sprintf("%s:%d belongs to the problem at %s and to the fine entry at %s", at.File, at.Line, p.Where(), f.Where()))
				}
			}
		}
	}
	return out
}

// Misplaced returns what is wrong with the lines that the entries name. length
// holds the number of lines of each file after the change, and changed the
// files that change.diff shows: a learner can comment on no other.
func Misplaced(key []Finding, length map[string]int, changed []string) []string {
	var out []string
	for _, f := range key {
		if f.To < f.From {
			out = append(out, fmt.Sprintf("%s: the range ends before it starts", f.Where()))
		}
		var refused []string
		for _, at := range f.places() {
			n, exists := length[at.File]
			switch {
			case slices.Contains(refused, at.File):
			case !exists:
				refused = append(refused, at.File)
				out = append(out, fmt.Sprintf("%s: there is no %s in testdata/after", f.Where(), at.File))
			case !slices.Contains(changed, at.File):
				refused = append(refused, at.File)
				out = append(out, fmt.Sprintf("%s: change.diff leaves out %s, because it did not change", f.Where(), at.File))
			case at.Line < 1 || at.Line > n:
				out = append(out, fmt.Sprintf("%s: there is no line %s:%d, the file has %d lines", f.Where(), at.File, at.Line, n))
			}
		}
	}
	return out
}

// Render writes the change between two sets of files the way a review shows
// it, with the line numbers of the new file and + and - marks. A changed file
// is shown whole: what a reviewer has to check is often promised in a comment
// far from the change.
func Render(before, after map[string]string) string {
	names := slices.Collect(maps.Keys(before))
	for name := range after {
		if _, ok := before[name]; !ok {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	var b strings.Builder
	for _, name := range names {
		if before[name] == after[name] {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "=== %s\n", name)
		n := 0
		for _, l := range linediff.All(before[name], after[name]) {
			num := "    "
			if l.Op != '-' {
				n++
				num = fmt.Sprintf("%4d", n)
			}
			fmt.Fprintln(&b, strings.TrimRight(fmt.Sprintf("%s %c%s", num, l.Op, l.Text), " \t"))
		}
	}
	return b.String()
}

// DiffFiles returns the file names a rendered diff covers.
func DiffFiles(diff string) []string {
	var out []string
	for line := range strings.Lines(diff) {
		if name, ok := strings.CutPrefix(strings.TrimSpace(line), "=== "); ok {
			out = append(out, name)
		}
	}
	return out
}

var numbered = regexp.MustCompile(`^ *(\d+)(?:\s|$)`)

// LastLines returns the last line number of each file in a rendered diff.
func LastLines(diff string) map[string]int {
	last, file := map[string]int{}, ""
	for line := range strings.Lines(diff) {
		if name, ok := strings.CutPrefix(strings.TrimSpace(line), "=== "); ok {
			file = name
		} else if m := numbered.FindStringSubmatch(line); m != nil {
			last[file], _ = strconv.Atoi(m[1])
		}
	}
	return last
}
