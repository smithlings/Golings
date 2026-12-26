//go:build stage3

// Stage 3 of 3. People marry, leave, and change desks.
//
//   - Remove(name) takes somebody out of the book. It does nothing for a name that is not there.
//   - Rename(old, name) gives somebody a new name, and they keep their number. It returns false when old is
//     not in the book, or when somebody else has the new name.
//   - Swap(one, other) lets two people change numbers. It returns false when one of them is not in the
//     book.
//   - The new name may be the same as the old one, and one and other may be the same person. Then
//     nothing changes, and the result is true.
//   - After false, the book is as it was. Number and Name always tell the same story.

package phonebook

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// people checks the whole book from both sides: pairs is a name, its number, and so on.
func people(t *testing.T, when string, b *Book, pairs ...string) {
	t.Helper()
	has := map[string]bool{}
	for i := 0; i < len(pairs); i += 2 {
		number(t, when, b, pairs[i], pairs[i+1])
		name(t, when, b, pairs[i+1], pairs[i])
		has[pairs[i]], has[pairs[i+1]] = true, true
	}
	for _, who := range []string{"Ada", "Ben", "Cem", "Dora"} {
		if !has[who] {
			number(t, when, b, who, "")
		}
	}
	for _, n := range []string{"201", "202", "203"} {
		if !has[n] {
			name(t, when, b, n, "")
		}
	}
	length(t, when, b, len(pairs)/2)
}

func adaAndBen() *Book {
	b := New()
	b.Add("Ada", "201")
	b.Add("Ben", "202")
	return b
}

func result(t *testing.T, call string, got, want bool) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", call, got, want)
	}
}

func TestRemove(t *testing.T) {
	b := adaAndBen()
	b.Remove("Cem")
	people(t, "Remove of Cem, who is not there", b, "Ada", "201", "Ben", "202")
	b.Remove("Ada")
	people(t, "Remove of Ada", b, "Ben", "202")
	b.Add("Cem", "201")
	people(t, "then Cem got 201", b, "Ben", "202", "Cem", "201")
	b.Remove("Ada")
	people(t, "then Remove of Ada once more", b, "Ben", "202", "Cem", "201")
}

func TestRename(t *testing.T) {
	b := adaAndBen()
	result(t, `Rename("Ada", "Dora")`, b.Rename("Ada", "Dora"), true)
	people(t, "Ada is called Dora now", b, "Dora", "201", "Ben", "202")
	result(t, `Rename("Dora", "Dora")`, b.Rename("Dora", "Dora"), true)
	people(t, "Dora is still called Dora", b, "Dora", "201", "Ben", "202")
}

func TestRenameRefused(t *testing.T) {
	b := adaAndBen()
	result(t, `Rename("Ada", "Ben") with a Ben in the book`, b.Rename("Ada", "Ben"), false)
	people(t, "Ada may not be called Ben", b, "Ada", "201", "Ben", "202")
	result(t, `Rename("Cem", "Dora") without a Cem`, b.Rename("Cem", "Dora"), false)
	people(t, "Cem is not there to be renamed", b, "Ada", "201", "Ben", "202")
	result(t, `Rename("Cem", "Cem") without a Cem`, b.Rename("Cem", "Cem"), false)
	people(t, "Cem is not there to be renamed", b, "Ada", "201", "Ben", "202")
}

func TestSwap(t *testing.T) {
	b := adaAndBen()
	result(t, `Swap("Ada", "Ben")`, b.Swap("Ada", "Ben"), true)
	people(t, "Ada and Ben changed numbers", b, "Ada", "202", "Ben", "201")
	result(t, `Swap("Ada", "Ada")`, b.Swap("Ada", "Ada"), true)
	people(t, "Ada changed numbers with herself", b, "Ada", "202", "Ben", "201")
}

func TestSwapRefused(t *testing.T) {
	b := adaAndBen()
	result(t, `Swap("Ada", "Cem") without a Cem`, b.Swap("Ada", "Cem"), false)
	people(t, "Ada cannot change with Cem", b, "Ada", "201", "Ben", "202")
	result(t, `Swap("Cem", "Ada") without a Cem`, b.Swap("Cem", "Ada"), false)
	people(t, "Cem cannot change with Ada", b, "Ada", "201", "Ben", "202")
	result(t, `Swap("Cem", "Cem") without a Cem`, b.Swap("Cem", "Cem"), false)
	people(t, "Cem cannot change with Cem", b, "Ada", "201", "Ben", "202")
}

// TestLongDay makes changes at random, and compares the book with a list after each of them.
func TestLongDay(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 14))
	b, who := New(), map[string]string{} // the number of each name
	names := []string{"Ada", "Ben", "Cem", "Dora"}
	for step := range 2000 {
		one, other := names[r.IntN(4)], names[r.IntN(4)]
		_, ok1 := who[one]
		_, ok2 := who[other]
		var did string
		switch r.IntN(4) {
		case 0:
			n := fmt.Sprint(201 + r.IntN(3))
			for name, taken := range who {
				if taken == n && name != one {
					n = fmt.Sprint(300 + step)
				}
			}
			did = fmt.Sprintf("Add(%q, %q)", one, n)
			b.Add(one, n)
			who[one] = n
		case 1:
			did = fmt.Sprintf("Remove(%q)", one)
			b.Remove(one)
			delete(who, one)
		case 2:
			did = fmt.Sprintf("Rename(%q, %q)", one, other)
			want := ok1 && (!ok2 || one == other)
			result(t, did, b.Rename(one, other), want)
			if want {
				n := who[one]
				delete(who, one)
				who[other] = n
			}
		case 3:
			did = fmt.Sprintf("Swap(%q, %q)", one, other)
			result(t, did, b.Swap(one, other), ok1 && ok2)
			if ok1 && ok2 {
				who[one], who[other] = who[other], who[one]
			}
		}
		var pairs []string
		for name, n := range who {
			pairs = append(pairs, name, n)
		}
		if people(t, fmt.Sprintf("after %d changes, the last one %s", step+1, did), b, pairs...); t.Failed() {
			return
		}
	}
}
