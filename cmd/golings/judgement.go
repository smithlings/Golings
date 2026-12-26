package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/smithlings/golings/internal/judgement"
	"github.com/smithlings/golings/internal/predict"
)

const (
	cueGuide      = "guides/instincts.md"
	cueExercises  = 4 // a cue shows up in at least this many exercises
	cueChapters   = 3 // in at least this many chapters
	snippetMin    = 3
	snippetMax    = 25
	explainLength = 100 // bytes
)

// verifyJudgement checks the judgement exercises and drills whose name
// starts with only, or all of them and the cue table when only is "". Each
// claim in a key is backed by a test in testdata/proof/ that runs the lines
// the learner reads.
func verifyJudgement(ctx context.Context, only string) error {
	dirs, err := exercises("exercises")
	if err != nil {
		return err
	}
	cues := map[string][]string{}
	for _, c := range judgement.ParseCues(readText(cueGuide)) {
		cues[c.ID] = c.Exercises
	}
	checked, bad := 0, 0
	used := map[string][]string{} // cue to the exercises that key it
	run := func(label string, check func(v *judgeCheck)) {
		v := &judgeCheck{ctx: ctx, cues: cues, used: used, name: label}
		check(v)
		checked++
		for _, p := range v.problems {
			fmt.Printf("JUDGE  %s: %s\n", label, p)
		}
		if len(v.problems) > 0 {
			bad++
		}
	}
	for _, dir := range dirs {
		if kind := docKind(dir); kind != "" && strings.HasPrefix(name(dir), only) {
			run(name(dir), func(v *judgeCheck) { v.exercise(dir, kind) })
		}
	}
	drills, _ := filepath.Glob(filepath.Join("drills", "*", "TRIAGE.md"))
	for _, f := range drills {
		dir := filepath.Dir(f)
		if label := filepath.ToSlash(dir); strings.HasPrefix(label, only) || strings.HasPrefix(filepath.Base(dir), only) {
			run(label, func(v *judgeCheck) {
				v.readable(readText(f), readText(filepath.Join(dir, "KEY.md")), "TRIAGE.md", true)
				v.triage(readText(f), readText(filepath.Join(dir, "KEY.md")), dir, 4, 12)
			})
		}
	}
	if checked == 0 && current != nil {
		fmt.Printf("The pack %s has no triage, review or first-move exercise.\n", current.name)
		return nil
	}
	if only != "" && checked == 0 {
		return fmt.Errorf("no judgement exercise or drill starts with %q", only)
	}
	if only == "" && current == nil {
		for _, p := range cueProblems(judgement.ParseCues(readText(cueGuide)), used, dirs) {
			bad++
			fmt.Printf("CUE    %s\n", p)
		}
	}
	fmt.Printf("\n%d judgement exercises and drills checked, %d cues, %d problems\n", checked, len(cues), bad)
	if bad > 0 {
		return fmt.Errorf("%d judgement checks failed", bad)
	}
	return nil
}

// cueProblems returns what is wrong with the cue table: names that do not
// exist, and cues in too few exercises or chapters.
func cueProblems(cues []judgement.Cue, used map[string][]string, dirs []string) []string {
	var out []string
	for _, c := range cues {
		chapters := map[string]bool{}
		for _, e := range c.Exercises {
			chapters[path.Dir(e)] = true
			if !slices.Contains(dirs, filepath.Join("exercises", filepath.FromSlash(e))) {
				out = append(out, fmt.Sprintf("%s lists %s, which does not exist", c.ID, e))
			}
		}
		if len(c.Exercises) < cueExercises || len(chapters) < cueChapters {
			out = append(out, fmt.Sprintf("%s is in %d exercises and %d chapters, want at least %d and %d", c.ID, len(c.Exercises), len(chapters), cueExercises, cueChapters))
		}
		for _, e := range used[c.ID] {
			if !strings.HasPrefix(e, "drills/") && !slices.Contains(c.Exercises, e) {
				out = append(out, fmt.Sprintf("%s is used by %s, which its row does not list", c.ID, e))
			}
		}
	}
	return out
}

// judgeCheck collects the problems of one judgement exercise.
type judgeCheck struct {
	ctx      context.Context
	cues     map[string][]string
	used     map[string][]string
	name     string
	problems []string
}

func (v *judgeCheck) addf(format string, args ...any) {
	v.problems = append(v.problems, fmt.Sprintf(format, args...))
}

func (v *judgeCheck) cue(where, id string) {
	if _, ok := v.cues[id]; !ok {
		v.addf("%s: cue %q is not in %s", where, id, cueGuide)
	}
	if !slices.Contains(v.used[id], v.name) {
		v.used[id] = append(v.used[id], v.name)
	}
}

func (v *judgeCheck) explained(where, text string) {
	if len(text) < explainLength {
		v.addf("%s: the explanation is only %d bytes long", where, len(text))
	}
}

func (v *judgeCheck) exercise(dir, kind string) {
	sol := filepath.Join("solutions", name(dir))
	doc, solved := readText(filepath.Join(dir, kind)), readText(filepath.Join(sol, kind))
	key := readText(filepath.Join(sol, "KEY.md"))
	if !docBlank(dir) {
		v.addf("%s ships with answers in it", kind)
	}
	if trimmed(judgement.Blank(solved)) != trimmed(judgement.Blank(doc)) {
		v.addf("%s differs from the copy in solutions/ in more than its answers", kind)
	}
	if kind == "TRIAGE.md" && !slices.ContainsFunc(predict.ParseFenced(doc), func(s predict.Section) bool { return s.Question == judgement.NextTime }) {
		v.addf("%s has no \"## %s\" section", kind, judgement.NextTime)
	}
	v.readable(doc, key, kind, false)
	switch kind {
	case "TRIAGE.md":
		v.triage(doc, key, sol, 8, 12)
	case "REVIEW.md":
		v.review(dir, sol, key)
	default:
		v.first(doc, key, solved)
	}
}

// readable reports what the parsers skip, since a learner meets it as a wrong
// answer of the runner and not as an error.
func (v *judgeCheck) readable(doc, key, kind string, drill bool) {
	v.problems = append(v.problems, judgement.UnreadableDoc(doc, kind, drill)...)
	v.problems = append(v.problems, judgement.UnreadableKey(key, kind)...)
}

func (v *judgeCheck) triage(doc, keyDoc, dir string, least, most int) {
	cases, keys := judgement.ParseTriage(doc), judgement.ParseTriageKey(keyDoc)
	if len(cases) < least || len(cases) > most {
		v.addf("%d cases, want %d to %d", len(cases), least, most)
	}
	if len(keys) != len(cases) {
		v.addf("%d cases but %d keys", len(cases), len(keys))
	}
	fine := 0
	for i, c := range cases {
		where := fmt.Sprintf("case %d", c.N)
		k, ok := keys[c.N]
		if c.N != i+1 || !ok {
			v.addf("%s: numbers must run from 1 and each needs a key", where)
			continue
		}
		if k.Verdict == "fine" {
			fine++
		}
		v.cue(where, k.Cue)
		v.explained(where, k.Text)
		if m := otherCase.FindString(prose(c.Prompt) + "\n" + k.Text); m != "" {
			v.addf("%s: mentions %q, but drill shows each case alone", where, m)
		}
		v.snippets(c, filepath.Join(dir, "testdata", "proof", fmt.Sprintf("c%02d", c.N)))
	}
	if share := 100 * fine / max(1, len(cases)); share < 25 || share > 45 {
		v.addf("%d of %d cases are fine, want 25%% to 45%%", fine, len(cases))
	}
	v.goTest("the proof", filepath.Join(dir, "testdata", "proof"))
}

var otherCase = regexp.MustCompile(`(?i)\bcases? \d+`)

// prose is text without its fenced blocks: a switch may well say "case 404:".
func prose(text string) string {
	var out []string
	for i, part := range strings.Split(text, "```") {
		if i%2 == 0 {
			out = append(out, part)
		}
	}
	return strings.Join(out, "\n")
}

// snippets checks that what the learner reads is what the proof runs.
func (v *judgeCheck) snippets(c judgement.Case, proof string) {
	where := fmt.Sprintf("case %d", c.N)
	if len(c.Code) == 0 {
		v.addf("%s has no code", where)
	}
	var sources []string
	for _, body := range readTree(proof) {
		sources = append(sources, body)
	}
	total := 0
	for _, code := range c.Code {
		total += judgement.CodeLen(code)
		if !slices.ContainsFunc(sources, func(s string) bool { return judgement.Contains(s, code) }) {
			v.addf("%s: the snippet is not in %s line for line", where, filepath.ToSlash(proof))
		}
	}
	if total < snippetMin || total > snippetMax {
		v.addf("%s: %d lines of code, want %d to %d", where, total, snippetMin, snippetMax)
	}
}

func (v *judgeCheck) review(dir, sol, keyDoc string) {
	before, after := readTree(filepath.Join(sol, "testdata", "before")), readTree(filepath.Join(sol, "testdata", "after"))
	want := judgement.Render(before, after)
	for _, d := range []string{dir, sol} {
		if readText(filepath.Join(d, "change.diff")) != want {
			v.addf("change.diff in %s is stale: go run ./cmd/golings render %s", filepath.ToSlash(d), name(dir))
		}
	}
	kinds := map[string]int{}
	for _, f := range judgement.ParseReviewKey(keyDoc) {
		kinds[f.Kind]++
		if f.Kind != "style" {
			v.cue(f.Where(), f.Cue)
		}
		v.explained(f.Where(), f.Text)
	}
	length := map[string]int{}
	for file, text := range after {
		length[file] = strings.Count(text, "\n")
	}
	key := judgement.ParseReviewKey(keyDoc)
	for _, problem := range slices.Concat(judgement.Misplaced(key, length, judgement.DiffFiles(want)), judgement.Clashes(key)) {
		v.addf("%s", problem)
	}
	if kinds["problem"] < 2 || kinds["fine"] < 1 {
		v.addf("%d problems and %d fine entries, want at least 2 and 1", kinds["problem"], kinds["fine"])
	}
	v.goTest("the changed code", filepath.Join(sol, "testdata", "after"))
	v.goTest("the proof", filepath.Join(sol, "testdata", "proof"))
}

func (v *judgeCheck) first(doc, keyDoc, solved string) {
	key := judgement.ParseFirstKey(keyDoc)
	var listed []string
	for _, c := range key.Checks {
		listed = append(listed, c.Letter)
		v.explained("check "+c.Letter, c.Text)
		if c.Cost == "" {
			v.addf("check %s has no cost", c.Letter)
		}
	}
	right := 0
	for _, c := range key.Causes {
		listed = append(listed, c.Number)
		v.explained("cause "+c.Number, c.Text)
		if c.Right {
			right++
		}
	}
	if right != 1 {
		v.addf("%d causes are right, want 1", right)
	}
	offered := judgement.Listed(doc)
	slices.Sort(offered)
	slices.Sort(listed)
	if !slices.Equal(offered, listed) {
		v.addf("FIRST.md lists %v, KEY.md has %v", offered, listed)
	}
	if len(key.Checks) != 5 || len(key.Causes) < 4 {
		v.addf("%d checks and %d causes, want 5 and at least 4", len(key.Checks), len(key.Causes))
	}
	var moves []string
	for _, m := range judgement.ParseFirst(solved).Moves {
		if m.Check != "" {
			moves = append(moves, m.Check)
		}
	}
	if len(key.Moves) == 0 || !slices.Equal(moves, key.Moves) {
		v.addf("the solution takes moves %v, the order in KEY.md is %v", moves, key.Moves)
	}
	v.cue("order", key.Cue)
	v.explained("order", key.Why)
}

// goTest runs the tests below dir. It turns vet off: proofs hold code that is
// wrong on purpose.
func (v *judgeCheck) goTest(what, dir string) {
	tests := false
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		tests = tests || err == nil && strings.HasSuffix(path, "_test.go")
		return nil
	})
	if !tests {
		v.addf("%s has no tests in %s", what, filepath.ToSlash(dir))
		return
	}
	out, err := exec.CommandContext(v.ctx, "go", "test", "-vet=off", "-timeout", testTimeout().String(), "./"+filepath.ToSlash(dir)+"/...").CombinedOutput()
	if err != nil {
		v.addf("%s fails:\n%s", what, indent(firstLines(string(out), 12)))
	}
}

// render rebuilds change.diff, so nobody edits line numbers by hand.
func render(exercise string) error {
	exercise = strings.Trim(strings.TrimPrefix(filepath.ToSlash(exercise), "exercises/"), "/")
	sol := filepath.Join("solutions", exercise)
	diff := judgement.Render(readTree(filepath.Join(sol, "testdata", "before")), readTree(filepath.Join(sol, "testdata", "after")))
	if diff == "" {
		return fmt.Errorf("%s has no change between testdata/before and testdata/after", sol)
	}
	for _, d := range []string{filepath.Join("exercises", exercise), sol} {
		if err := os.WriteFile(filepath.Join(d, "change.diff"), []byte(diff), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// readTree returns every file below dir by its slash-separated path.
func readTree(dir string) map[string]string {
	files := map[string]string{}
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, path)
			files[filepath.ToSlash(rel)] = readText(path)
		}
		return nil
	})
	return files
}
