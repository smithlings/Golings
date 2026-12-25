package judgement

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"
)

const triageDoc = "# T\n\n## 1. One\n\nContext: with a colon.\n\n```go\nWhy: x\n```\n\nVerdict: %s\nWhy: %s\nSure: %s\n\n## 2. Two\n\n```text\nlog\n```\n\n```go\ny()\n```\n\nVerdict:\nWhy:\nSure:\n\n## Next time\n"

func TestCaseOpen(t *testing.T) {
	tests := []struct {
		verdict, why, sure string
		open               bool
	}{
		{"fine", "because", "80%", false},
		{"Broken.", "because", "100 %", false},
		{"", "because", "80%", true},
		{"maybe", "because", "80%", true},
		{"fine", "", "80%", true},
		{"fine", "because", "80", true}, // still typing
		{"fine", "because", "49%", true},
		{"fine", "because", "101%", true},
	}
	for _, tc := range tests {
		for _, eol := range []string{"\n", "\r\n"} {
			doc := strings.ReplaceAll(fmt.Sprintf(triageDoc, tc.verdict, tc.why, tc.sure), "\n", eol)
			c := ParseTriage(doc)[0]
			if got := c.Open() != ""; got != tc.open {
				t.Errorf("%+v: open = %v (%s)", tc, got, c.Open())
			}
		}
	}
}

func TestParseTriageCode(t *testing.T) {
	cases := ParseTriage(triageDoc)
	if len(cases) != 2 {
		t.Fatalf("%d cases, want 2", len(cases))
	}
	if !slices.Equal(cases[0].Code, []string{"Why: x"}) {
		t.Errorf("a field name inside code was read as a field: %q", cases[0].Code)
	}
	if !slices.Equal(cases[1].Code, []string{"y()"}) {
		t.Errorf("a text block counts as code: %q", cases[1].Code)
	}
}

func TestLockKeepsFirstAnswers(t *testing.T) {
	c := func(n int, verdict string) Case {
		return Case{N: n, Verdict: verdict, Why: "w", Sure: "70%"}
	}
	locked := Lock(nil, []Case{c(1, "fine"), {N: 2}, c(3, "fine")})
	if len(locked) != 1 {
		t.Fatalf("locked %v, want only case 1: case 2 is open", locked)
	}
	locked = Lock(ParseAnswers(FormatAnswers(locked)), []Case{c(1, "broken"), c(2, "depends")})
	if len(locked) != 2 || locked[0].Verdict != "fine" || locked[1].Verdict != "depends" {
		t.Errorf("got %v, want the first answer to case 1 kept", locked)
	}
}

func TestCalibration(t *testing.T) {
	keys := map[int]Key{1: {Verdict: "fine"}, 2: {Verdict: "fine"}, 3: {Verdict: "broken"}}
	got := Calibration([]Answer{{1, "fine", "", 90}, {2, "broken", "", 100}, {3, "broken", "", 69}}, keys)
	want := []string{"when you said 50 to 69% you were right 1 of 1", "when you said 90 to 100% you were right 1 of 2"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestContains(t *testing.T) {
	source := "package p\n\nfunc F() {\n\ta()\n\n\tb()\n}\n"
	for snippet, want := range map[string]bool{"a()\nb()": true, "func F() {\n    a()": true, "b()\na()": false, "a()\nc()": false, "": false} {
		if got := Contains(source, snippet); got != want {
			t.Errorf("Contains(%q) = %v", snippet, got)
		}
	}
}

func TestBlank(t *testing.T) {
	answered := fmt.Sprintf(triageDoc, "fine", "a\nsecond line", "80%") + "cue: Next time I see it\n"
	if got, want := Blank(answered), Blank(fmt.Sprintf(triageDoc, "", "", "")); got != want {
		t.Errorf("Blank left answers behind:\n%s", got)
	}
}

func TestComments(t *testing.T) {
	doc := "## Your comments\n\n- store.go:12 rows leak\n`a/b.go:3`: no deadline\nc.go:7-9 a range\nstore.go 14 typo\n\n## Next time\nx.go:1 not a comment\n"
	comments, bad := ParseComments(doc)
	want := []Comment{{"store.go", 12, "rows leak"}, {"a/b.go", 3, "no deadline"}, {"c.go", 7, "a range"}}
	if !slices.Equal(comments, want) || !slices.Equal(bad, []string{"store.go 14 typo"}) {
		t.Errorf("got %v and bad %q", comments, bad)
	}
}

func TestGrade(t *testing.T) {
	key := ParseReviewKey("## a.go:10-12\nkind: problem\nalso: 30, 31\ncue: x\ntext\n\n## a.go:13\nkind: fine\ncue: y\ntext\n\n## a.go:20\nkind: style\ntext\n")
	tests := []struct {
		line, hit int // hit is -1 for a line the key does not list
	}{{9, 0}, {12, 0}, {13, 1}, {14, -1}, {15, -1}, {20, 2}, {21, -1}, {8, -1}, {31, 0}}
	for _, tc := range tests {
		s := Grade([]Comment{{"a.go", tc.line, "t"}}, key)
		if got := len(s.Unlisted) == 1; got != (tc.hit < 0) || tc.hit >= 0 && len(s.Hits[tc.hit]) != 1 {
			t.Errorf("line %d: %+v, want entry %d", tc.line, s, tc.hit)
		}
	}
	if s := Grade([]Comment{{"b.go", 11, "t"}}, key); len(s.Unlisted) != 1 {
		t.Errorf("a comment on another file matched: %+v", s)
	}
}

func TestRender(t *testing.T) {
	before := map[string]string{"same.go": "x\n", "a.go": "1\n2\n3\n4\n5\n6\n7\n8\n9\n"}
	after := map[string]string{"same.go": "x\n", "a.go": "1\n2\n3\n4\nfive\n6\n7\n8\n9\n", "new.go": "n\n"}
	want := "=== a.go\n   1  1\n   2  2\n   3  3\n   4  4\n     -5\n   5 +five\n   6  6\n   7  7\n   8  8\n   9  9\n\n=== new.go\n   1 +n\n"
	if got := Render(before, after); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if got := DiffFiles(want); !slices.Equal(got, []string{"a.go", "new.go"}) {
		t.Errorf("DiffFiles = %v", got)
	}
	if got := LastLines("=== a.go\n   1  x\n     -\t9 old\n   2 +\ty\n\n=== b.go\n   1 +z\n"); got["a.go"] != 2 || got["b.go"] != 1 {
		t.Errorf("LastLines = %v", got)
	}
}

func TestParseFirst(t *testing.T) {
	d := ParseFirst("## Move 1\nExpect: many\n  goroutines\nCheck: B.\n\n## Move 2\nExpect:\nCheck:\n\n## Cause\nCause: 3\n")
	if len(d.Moves) != 2 || d.Moves[0] != (Move{"many\n  goroutines", "b"}) || d.Moves[1] != (Move{}) || d.Cause != "3" {
		t.Errorf("got %+v", d)
	}
}

func TestRecord(t *testing.T) {
	now := time.Date(2026, 1, 30, 9, 0, 0, 0, time.UTC)
	p := Progress{}.Record(true, now)
	if p.Box != 1 || p.Due != "2026-01-31" {
		t.Errorf("after a catch: %+v", p)
	}
	for range 9 {
		p = p.Record(true, now)
	}
	if p.Due != "2026-03-06" {
		t.Errorf("the longest wait ends %s, want 35 days on", p.Due)
	}
	if p = p.Record(false, now); p.Box != 0 || p.Due != "2026-01-30" || p.Seen != 11 || p.Caught != 10 {
		t.Errorf("after a miss: %+v", p)
	}
}

func TestPick(t *testing.T) {
	now := time.Date(2026, 1, 30, 9, 0, 0, 0, time.UTC)
	keep := func([]Item) {}
	pool := []Item{
		{ID: "later", Cue: "later", Bank: true},
		{ID: "unseen", Cue: "unseen", Bank: true},
		{ID: "due-met", Cue: "due"},
		{ID: "due-shown", Cue: "due", Bank: true},
		{ID: "due-new", Cue: "due", Bank: true},
		{ID: "overdue", Cue: "overdue"},
	}
	cues := map[string]Progress{
		"later":   {Seen: 1, Box: 3, Due: "2026-02-03"},
		"due":     {Seen: 1, Box: 1, Due: "2026-01-30"},
		"overdue": {Seen: 1, Box: 2, Due: "2026-01-02"},
	}
	shown := map[string]string{"due-shown": "2026-01-29"}
	ids := func(items []Item) (out []string) {
		for _, it := range items {
			out = append(out, it.ID)
		}
		return out
	}
	if got, want := ids(Pick(pool, cues, shown, now, 4, keep)), []string{"overdue", "due-new", "due-met", "unseen"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	cues["due"] = Progress{Seen: 1, Due: "2026-01-30"}
	shown["due-new"] = "2026-01-30"
	if got, want := ids(Pick(pool, cues, shown, now, 4, keep)), []string{"due-met", "due-shown", "overdue", "unseen"}; !slices.Equal(got, want) {
		t.Errorf("a cue missed last time, and a case shown today: got %v, want %v", got, want)
	}
	if got := ids(Pick(pool, cues, shown, now, 9, keep)); len(got) != len(pool) {
		t.Errorf("with nothing else to ask, the limit per cue must give way: %v", got)
	}
	shown["unseen"] = "2026-01-30"
	if got := ids(Pick(pool, cues, shown, now, 9, keep)); len(got) != len(pool)-1 || slices.Contains(got, "unseen") {
		t.Errorf("the only case of a cue came back the same day: %v", got)
	}
}

func TestParseCues(t *testing.T) {
	doc := "| Id | Cue | S | C | F | Exercises |\n| --- | --- | --- | --- | --- | --- |\n| `map-order` | a | b | `go test -count=20` | d | `x/1`, `y/2` |\n"
	got := ParseCues(doc)
	if len(got) != 1 || got[0].ID != "map-order" || !slices.Equal(got[0].Exercises, []string{"x/1", "y/2"}) {
		t.Errorf("got %+v", got)
	}
}

func TestCueLines(t *testing.T) {
	doc := "## Next time\n- `map-order`: Next time I see a range over a map, I check the output order\nnil-map-write: Next time I see ..., I check ...\ntyped-nil: Next time I see a pointer\n"
	got, half := CueLines(doc)
	if len(got) != 1 || got["map-order"] != "Next time I see a range over a map, I check the output order" {
		t.Errorf("got %q", got)
	}
	if !half["typed-nil"] || !half["nil-map-write"] || half["map-order"] {
		t.Errorf("half-written lines: %v", half)
	}
}

// Any sentence with a sign and something to do counts, whatever its verb.
func TestCueLinesOwnWords(t *testing.T) {
	for line, want := range map[string]bool{
		"Next time I see a division, I try the numbers at the limit": true,
		"next time i see a range over a map i sort the keys first":   true,
		"Next time I see a cache, I'll ask who empties it":           true,
		"Next time I see a pointer":                                  false,
		"Next time I see a pointer, I check":                         false,
		"Next time I see ..., I check ...":                           false,
		"I try the numbers at the limit":                             false,
	} {
		got, half := CueLines("## Next time\nc: " + line + "\n")
		if (got["c"] == line) != want || half["c"] == want {
			t.Errorf("%q counts: %v, want %v", line, !want, want)
		}
	}
}

func TestForgivingTriage(t *testing.T) {
	cases := ParseTriage("# T\n\n## 1. One\n\n```md\n## 9. not a case\nVerdict: code\n```\n\nverdict: Fine\nwhy: w\nSURE: 80 %.\n")
	if len(cases) != 1 || cases[0].Open() != "" || cases[0].Verdict != "fine" || cases[0].Percent() != 80 {
		t.Errorf("got %+v", cases)
	}
}

const sharedKey = "## a.go:10\nkind: problem\nalso: 30\ncue: x\ntext\n\n## a.go:20\nkind: problem\nalso: 30, 40\ncue: y\ntext\n\n## a.go:50\nkind: problem\nalso: 40\ncue: z\ntext\n\n## a.go:60\nkind: fine\ncue: w\ntext\n"

func TestGradeSharedLine(t *testing.T) {
	key := ParseReviewKey(sharedKey)
	for line, want := range map[int][]int{10: {0}, 11: {0}, 30: {0, 1}, 31: nil, 40: {1, 2}, 60: {3}} {
		s := Grade([]Comment{{"a.go", line, "t"}}, key)
		var got []int
		for i := range key {
			if len(s.Hits[i]) > 0 {
				got = append(got, i)
			}
			if len(s.Hits[i]) > 0 && Unsure(s.Hits[i]) != (len(want) > 1) {
				t.Errorf("line %d: entry %d is unsure: %v", line, i, Unsure(s.Hits[i]))
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("line %d counts for %v, want %v", line, got, want)
		}
	}
	s := Grade([]Comment{{"a.go", 30, "t"}, {"a.go", 10, "t"}}, key)
	if Unsure(s.Hits[0]) || !Unsure(s.Hits[1]) {
		t.Error("a comment on a line of its own settles the first problem and not the second")
	}
	for _, tc := range []struct {
		lines []int
		found []int
	}{
		{[]int{30}, []int{0}},
		{[]int{20, 30}, []int{0, 1}},
		{[]int{30, 20}, []int{0, 1}},
		{[]int{30, 30}, []int{0, 1}},
		{[]int{30, 40}, []int{0, 1}},
		{[]int{10, 10, 60}, []int{0}},
	} {
		var comments []Comment
		for _, line := range tc.lines {
			comments = append(comments, Comment{"a.go", line, "t"})
		}
		if got := slices.Sorted(maps.Keys(Grade(comments, key).Found)); !slices.Equal(got, tc.found) {
			t.Errorf("lines %v find %v, want %v", tc.lines, got, tc.found)
		}
	}
	if got := (Hit{Problems: 3}).Shared(); !strings.Contains(got, "3 problems; check that your comment names them all") {
		t.Error(got)
	}
}

func TestClashes(t *testing.T) {
	if got := Clashes(ParseReviewKey(sharedKey)); len(got) != 0 {
		t.Errorf("a line under several problems: %v", got)
	}
	bad := strings.Replace(sharedKey, "also: 40", "also: 40, 60", 1)
	want := []string{"a.go:60 belongs to the problem at a.go:50 and to the fine entry at a.go:60"}
	if got := Clashes(ParseReviewKey(bad)); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAlsoInAnotherFile(t *testing.T) {
	key := ParseReviewKey("## a_test.go:32\nkind: problem\nalso: 31, 33-34, 40, a.go:7-8\ncue: x\ntext\n\n## a_test.go:50\nkind: problem\nalso: a.go:8\ncue: y\ntext\n\n## a.go:20\nkind: fine\ncue: z\ntext\n")
	if got := key[0].Covers(); got != "a_test.go:31-34" {
		t.Errorf("Covers = %s", got)
	}
	if got := key[1].Covers(); got != "a_test.go:50" {
		t.Errorf("Covers = %s", got)
	}
	for at, want := range map[Place][]int{
		{"a.go", 7}: {0}, {"a.go", 8}: {0, 1}, {"a.go", 6}: nil, {"a.go", 9}: nil,
		{"a.go", 32}: nil, {"a.go", 40}: nil, {"a_test.go", 7}: nil, {"a_test.go", 34}: {0},
	} {
		s := Grade([]Comment{{at.File, at.Line, "t"}}, key)
		var got []int
		for i := range key {
			if len(s.Hits[i]) > 0 {
				got = append(got, i)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%v counts for %v, want %v", at, got, want)
		}
	}
}

func TestMisplaced(t *testing.T) {
	length := map[string]int{"a.go": 20, "a_test.go": 50, "same.go": 9}
	changed := []string{"a.go", "a_test.go"}
	entry := func(also string) []Finding {
		return ParseReviewKey("## a_test.go:3\nkind: problem\nalso: " + also + "\ncue: x\ntext\n\n## a.go:20\nkind: fine\ncue: y\ntext\n")
	}
	for also, want := range map[string][]string{
		"":                 nil,
		"5, 50, a.go:1-19": nil,
		"51":               {"a_test.go:3: there is no line a_test.go:51, the file has 50 lines"},
		"0":                {"a_test.go:3: there is no line a_test.go:0, the file has 50 lines"},
		"a.go:19-21":       {"a_test.go:3: there is no line a.go:21, the file has 20 lines"},
		"b.go:1-2":         {"a_test.go:3: there is no b.go in testdata/after"},
		"same.go:1":        {"a_test.go:3: change.diff leaves out same.go, because it did not change"},
	} {
		if got := Misplaced(entry(also), length, changed); !slices.Equal(got, want) {
			t.Errorf("also: %s: got %q, want %q", also, got, want)
		}
	}
	want := []string{"a.go:20 belongs to the problem at a_test.go:3 and to the fine entry at a.go:20"}
	if got := Clashes(entry("a.go:19-20")); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// An explanation or a prompt may start with an indented log or table.
func TestFirstLineKeepsIndentation(t *testing.T) {
	const want = "    1\n    2\n\ntext"
	for _, gap := range []string{"", "\n", "   \n\n"} {
		body := gap + "    1\n    2\n\ntext\n\n"
		if got := ParseFirstKey("## a\ncost: x\n" + body).Checks[0].Text; got != want {
			t.Errorf("check after %q: %q", gap, got)
		}
		if got := ParseTriageKey("## 1\nverdict: fine\ncue: c\n" + body)[1].Text; got != want {
			t.Errorf("case after %q: %q", gap, got)
		}
		if got := ParseReviewKey("## a.go:1\nkind: fine\ncue: c\n" + body)[0].Text; got != want {
			t.Errorf("finding after %q: %q", gap, got)
		}
		if got := ParseTriage("## 1. T\n" + body + "Verdict:\nWhy:\nSure:\n")[0].Prompt; got != want {
			t.Errorf("prompt after %q: %q", gap, got)
		}
	}
}
