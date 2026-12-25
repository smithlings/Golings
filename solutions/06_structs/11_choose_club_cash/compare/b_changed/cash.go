package clubcash

import "slices"

// Book is a cash book.
type Book struct {
	entries []entry
	last    int // the number of the newest entry
	total   int // the sum of the entries whose money has arrived
	open    int // the sum of the others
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
	b.total += cents
	return b.last
}

// AddOpen writes an entry for money that is still on its way.
func (b *Book) AddOpen(cents int) int {
	b.last++
	b.entries = append(b.entries, entry{b.last, cents, true})
	b.open += cents
	return b.last
}

// Arrived says that the money of an entry is in the bank now.
func (b *Book) Arrived(number int) bool {
	i := b.find(number)
	if i < 0 || !b.entries[i].open {
		return false
	}
	b.open -= b.entries[i].cents
	b.total += b.entries[i].cents
	b.entries[i].open = false
	return true
}

func (b *Book) Change(number, cents int) bool {
	i := b.find(number)
	if i < 0 {
		return false
	}
	*b.sumFor(i) += cents - b.entries[i].cents
	b.entries[i].cents = cents
	return true
}

func (b *Book) Remove(number int) bool {
	i := b.find(number)
	if i < 0 {
		return false
	}
	*b.sumFor(i) -= b.entries[i].cents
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

// sumFor returns the sum that entry i is part of.
func (b *Book) sumFor(i int) *int {
	if b.entries[i].open {
		return &b.open
	}
	return &b.total
}

// Balance returns the money that is in the bank.
func (b *Book) Balance() int { return b.total }

// Open returns the money that is still on its way.
func (b *Book) Open() int { return b.open }
