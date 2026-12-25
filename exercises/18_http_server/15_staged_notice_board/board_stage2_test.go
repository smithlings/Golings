//go:build stage2

// Stage 2 of 3. The board has 4,000 notices, and the app loads them all on a slow
// phone. GET /notices now returns at most 20, and with them "next": the path from which
// the app gets the older ones, in the same form. The app uses it as it is, so you decide
// what it looks like. Every answer has 20 notices, except the last, and the last has no
// next. People read slowly, and others go on putting notices up. Whoever follows
// next to the end sees each notice that was there when he began, and none twice.

package noticeboard

import (
	"fmt"
	"slices"
	"testing"
)

// readAll follows next to the end. Between two answers it calls meanwhile.
func (p phone) readAll(path string, meanwhile func(page int)) (all []Notice) {
	p.t.Helper()
	for page := 1; path != ""; page++ {
		if page > 100 {
			p.t.Fatalf("after 100 answers there is still a next: %s", path)
		}
		notices, next := p.get(path)
		if len(notices) > 20 || next != "" && len(notices) != 20 {
			p.t.Fatalf("answer %d has %d notices and next=%q, want 20, and fewer only in the last one, which has no next", page, len(notices), next)
		}
		all = append(all, notices...)
		if path = next; path != "" && meanwhile != nil {
			meanwhile(page)
		}
	}
	return all
}

func (p phone) fill(n int) (newest []Notice) {
	for i := range n {
		newest = append(newest, p.put("lost", fmt.Sprint("umbrella ", i)))
	}
	slices.Reverse(newest)
	return newest
}

func TestPages(t *testing.T) {
	for _, n := range []int{0, 1, 19, 20, 21, 40, 65} {
		p := newPhone(t)
		want := p.fill(n)
		if got := p.readAll("/notices", nil); !slices.Equal(got, want) {
			t.Errorf("there are %d notices, and following next to the end gives the ids\n%v, want\n%v", n, ids(got), ids(want))
		}
	}
}

func TestNewNoticesMeanwhile(t *testing.T) {
	for _, more := range []int{1, 7, 20, 33} {
		p := newPhone(t)
		want := p.fill(65)
		got := p.readAll("/notices", func(int) { p.fill(more) })
		if !slices.Equal(got, want) {
			t.Errorf("there were 65 notices, and %d more came after each answer. Following next gave the ids\n%v, want\n%v", more, ids(got), ids(want))
		}
	}
}

// Two people read at the same time, each at their own speed.
func TestTwoReaders(t *testing.T) {
	p := newPhone(t)
	want := p.fill(45)
	var second []Notice
	first := p.readAll("/notices", func(page int) {
		if page == 1 {
			second = p.readAll("/notices", nil)
		}
	})
	if !slices.Equal(first, want) || !slices.Equal(second, want) {
		t.Errorf("two people read 45 notices, and saw %d and %d, want all 45 each", len(first), len(second))
	}
}
