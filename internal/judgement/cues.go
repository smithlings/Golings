package judgement

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Progress is what the runner remembers about one cue.
type Progress struct {
	Seen   int    `json:"seen"`
	Caught int    `json:"caught"`
	Box    int    `json:"box"`
	Due    string `json:"due"`  // ISO date
	Line   string `json:"line"` // the learner's own "Next time I see ..."
}

// wait is how many days a cue rests in each box. A miss goes back to box 0.
var wait = []int{0, 1, 3, 7, 16, 35}

// Record returns p after one more answer on day now.
func (p Progress) Record(caught bool, now time.Time) Progress {
	p.Seen++
	if caught {
		p.Caught++
		p.Box = min(p.Box+1, len(wait)-1)
	} else {
		p.Box = 0
	}
	p.Due = now.AddDate(0, 0, wait[p.Box]).Format(time.DateOnly)
	return p
}

// Item is one case a drill can ask.
type Item struct {
	ID   string // path#number
	Cue  string
	Bank bool // from drills/, so not met in an exercise
	Case Case
	Key  Key
}

// Pick chooses up to n items: cues missed last time first, then the others
// that are due, the longest overdue leading, then cues never seen, then
// whatever is due next. No cue is asked more than twice, and no case twice in
// a day, unless there is nothing else. The only case of a cue never comes back
// the same day, since the learner still remembers its answer. Within a cue it prefers bank cases never
// shown, then the ones shown longest ago.
func Pick(pool []Item, cues map[string]Progress, shown map[string]string, now time.Time, n int, shuffle func([]Item)) []Item {
	today := now.Format(time.DateOnly)
	cases := map[string]int{}
	for _, it := range pool {
		cases[it.Cue]++
	}
	pool = slices.DeleteFunc(slices.Clone(pool), func(it Item) bool {
		return cases[it.Cue] == 1 && shown[it.ID] == today
	})
	shuffle(pool)
	rank := func(cue string) (int, string) {
		p, seen := cues[cue]
		switch {
		case !seen || p.Seen == 0:
			return 2, ""
		case p.Box == 0:
			return 0, p.Due
		case p.Due <= today:
			return 1, p.Due
		}
		return 3, p.Due
	}
	age := func(it Item) string {
		if day, ok := shown[it.ID]; ok {
			return day
		}
		if it.Bank {
			return ""
		}
		return "0000" // met in an exercise, a long time ago
	}
	slices.SortStableFunc(pool, func(a, b Item) int {
		ra, da := rank(a.Cue)
		rb, db := rank(b.Cue)
		if again := shown[a.ID] == today; again != (shown[b.ID] == today) {
			if again {
				return 1
			}
			return -1
		}
		return cmp.Or(cmp.Compare(ra, rb), cmp.Compare(da, db), cmp.Compare(age(a), age(b)))
	})
	var picked, rest []Item
	used := map[string]int{}
	for _, it := range pool {
		if len(picked) < n && used[it.Cue] < 2 && shown[it.ID] != today {
			used[it.Cue]++
			picked = append(picked, it)
			continue
		}
		rest = append(rest, it)
	}
	picked = append(picked, rest[:min(n-len(picked), len(rest))]...)
	shuffle(picked)
	return picked
}

// Cue is one row of the table in guides/instincts.md.
type Cue struct {
	ID        string
	Exercises []string
}

var backticked = regexp.MustCompile("`([^`]+)`")

// ParseCues reads the cue table: the id in the first column, the exercises
// that use it in the last.
func ParseCues(doc string) []Cue {
	var out []Cue
	for line := range strings.Lines(doc) {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if len(cells) != 6 {
			continue
		}
		id := backticked.FindStringSubmatch(cells[0])
		if id == nil {
			continue
		}
		c := Cue{ID: id[1]}
		for _, m := range backticked.FindAllStringSubmatch(cells[5], -1) {
			c.Exercises = append(c.Exercises, m[1])
		}
		out = append(out, c)
	}
	return out
}
