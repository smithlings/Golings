// The treasurer of a sports club keeps the cash book in a program: money that comes in, and
// money that goes out. "In December I added up all the entries by hand. The screen said 212.40
// more than I had."
//
// How a Book keeps its entries and its balance is up to you. Nothing below has to stay.
//
// Done when:
//
//   - A Book declared with var is an empty book, ready to use. Two books have nothing to do
//     with each other.
//   - Add(cents) writes an entry and returns its number: 1 for the first in this book, then 2,
//     3 and so on. Money that goes out is negative. A number is never given out again.
//   - Change(number, cents) corrects an entry, as often as somebody likes. Remove(number)
//     takes it out of the book. Both return false and change nothing when there is no such
//     entry, or not any more.
//   - Amount(number) returns the cents of an entry, and false when there is none.
//   - Balance() returns the sum of all entries in the book.
package clubcash

import "slices"

// Book is a cash book.
type Book struct {
	entries []entry
	last    int // the number of the newest entry
}

type entry struct{ number, cents int }

func (b *Book) find(number int) int {
	return slices.IndexFunc(b.entries, func(e entry) bool { return e.number == number })
}

func (b *Book) Add(cents int) int {
	b.last++
	b.entries = append(b.entries, entry{b.last, cents})
	return b.last
}

func (b *Book) Change(number, cents int) bool {
	i := b.find(number)
	if i < 0 {
		return false
	}
	b.entries[i].cents = cents
	return true
}

func (b *Book) Remove(number int) bool {
	i := b.find(number)
	if i < 0 {
		return false
	}
	b.entries = slices.Delete(b.entries, i, i+1)
	return true
}

func (b *Book) Amount(number int) (int, bool) {
	i := b.find(number)
	if i < 0 {
		return 0, false
	}
	return b.entries[i].cents, true
}

func (b *Book) Balance() int {
	total := 0
	for _, e := range b.entries {
		total += e.cents
	}
	return total
}
