package clubcash

import "slices"

// Book is a cash book.
type Book struct {
	entries []entry
	last    int // the number of the newest entry
}

type entry struct {
	number, cents int
	open          bool // the money has not arrived
}

func (b *Book) find(number int) int {
	return slices.IndexFunc(b.entries, func(e entry) bool { return e.number == number })
}

func (b *Book) Add(cents int) int {
	b.last++
	b.entries = append(b.entries, entry{b.last, cents, false})
	return b.last
}

// AddOpen writes an entry for money that is still on its way.
func (b *Book) AddOpen(cents int) int {
	b.last++
	b.entries = append(b.entries, entry{b.last, cents, true})
	return b.last
}

// Arrived says that the money of an entry is in the bank now.
func (b *Book) Arrived(number int) bool {
	i := b.find(number)
	if i < 0 || !b.entries[i].open {
		return false
	}
	b.entries[i].open = false
	return true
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

// Balance returns the money that is in the bank.
func (b *Book) Balance() int { return b.sum(false) }

// Open returns the money that is still on its way.
func (b *Book) Open() int { return b.sum(true) }

func (b *Book) sum(open bool) int {
	total := 0
	for _, e := range b.entries {
		if e.open == open {
			total += e.cents
		}
	}
	return total
}
