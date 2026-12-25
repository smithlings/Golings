//go:build stage2

// Stage 2 of 3. When the phone rings, the reception wants to see who is calling.
//
//   - Name(number) returns the name and true, or "" and false for a number that nobody in the book has.
//   - Somebody who gets a new number is not found under the old one any more. The old number may go to
//     a colleague later.
//   - The company has 4,000 numbers, and all its offices look them up here. 20,000 calls of Name take
//     less than 0.2 seconds, however many people are in the book.

package phonebook

import (
	"fmt"
	"testing"
	"time"
)

// name checks who has a number. want is "" for a number that nobody has.
func name(t *testing.T, when string, b *Book, number, want string) {
	t.Helper()
	if got, ok := b.Name(number); got != want || ok != (want != "") {
		t.Errorf("%s: Name(%q) = %q, %v; want %q, %v", when, number, got, ok, want, want != "")
	}
}

func TestWhoIsCalling(t *testing.T) {
	b := New()
	name(t, "in a new book", b, "201", "")
	b.Add("Ada", "201")
	b.Add("Ben", "202")
	name(t, "after Ada 201 and Ben 202", b, "201", "Ada")
	name(t, "after Ada 201 and Ben 202", b, "202", "Ben")
	name(t, "after Ada 201 and Ben 202", b, "203", "")
}

func TestOldNumber(t *testing.T) {
	b := New()
	b.Add("Ada", "201")
	b.Add("Ada", "300")
	name(t, "Ada had 201 and got 300", b, "300", "Ada")
	name(t, "Ada had 201 and got 300", b, "201", "")

	b.Add("Ben", "201")
	name(t, "then Ben got 201", b, "201", "Ben")
	b.Add("Ada", "301")
	name(t, "then Ada got 301", b, "201", "Ben")
	name(t, "then Ada got 301", b, "300", "")
	number(t, "then Ada got 301", b, "Ben", "201")
	length(t, "then Ada got 301", b, 2)
}

func TestSameNumberAgain(t *testing.T) {
	b := New()
	b.Add("Ada", "201")
	b.Add("Ada", "201")
	name(t, "Ada was added twice with 201", b, "201", "Ada")
	number(t, "Ada was added twice with 201", b, "Ada", "201")
}

func TestManyCalls(t *testing.T) {
	const people, calls, limit = 4000, 20_000, 200 * time.Millisecond
	b := New()
	numbers := make([]string, people)
	for i := range people {
		numbers[i] = fmt.Sprint(100000 + i)
		b.Add(fmt.Sprint("Person ", i), numbers[i])
	}
	most := 0 // of three attempts
	for range 3 {
		n := 0
		for start := time.Now(); n < calls && time.Since(start) < limit; n++ {
			b.Name(numbers[n*131%people])
		}
		most = max(most, n)
	}
	if most < calls {
		t.Errorf("in a book of %d people, only %d calls of Name were done in %v, want %d: how many people does one call look at?", people, most, limit, calls)
	}
}
