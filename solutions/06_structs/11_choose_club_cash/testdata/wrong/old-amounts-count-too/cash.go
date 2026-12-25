// Wrong: a correction is a line of its own, and Balance adds the old line as well.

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
