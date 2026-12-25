// I AM NOT DONE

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
	lines []line
	last  int // the number of the newest entry
}

// line is what the treasurer has typed. A correction is a line of its own.
type line struct{ number, cents int }

func (b *Book) Add(cents int) int {
	b.last++
	b.lines = append(b.lines, line{b.last, cents})
	return b.last
}

func (b *Book) Change(number, cents int) bool {
	if _, ok := b.Amount(number); !ok {
		return false
	}
	b.lines = append(b.lines, line{number, cents})
	return true
}

func (b *Book) Remove(number int) bool {
	if _, ok := b.Amount(number); !ok {
		return false
	}
	b.lines = slices.DeleteFunc(b.lines, func(l line) bool { return l.number == number })
	return true
}

func (b *Book) Amount(number int) (int, bool) {
	cents, found := 0, false
	for _, l := range b.lines { // the newest line comes last
		if l.number == number {
			cents, found = l.cents, true
		}
	}
	return cents, found
}

func (b *Book) Balance() int {
	sum := 0
	for _, l := range b.lines {
		sum += l.cents
	}
	return sum
}
