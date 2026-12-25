// Wrong: Remove sets the amount to 0, and an entry of 0 cents cannot be told from a removed one.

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
	b.entries[i].cents = 0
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
