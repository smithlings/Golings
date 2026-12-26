// Sound: an entry stays at its place and is only marked as removed, so its number is its position.

package clubcash

type entry struct {
	cents   int
	removed bool
}

type Book struct{ entries []entry }

func (b *Book) there(number int) bool {
	return number >= 1 && number <= len(b.entries) && !b.entries[number-1].removed
}

func (b *Book) Add(cents int) int {
	b.entries = append(b.entries, entry{cents: cents})
	return len(b.entries)
}

func (b *Book) Change(number, cents int) bool {
	if !b.there(number) {
		return false
	}
	b.entries[number-1].cents = cents
	return true
}

func (b *Book) Remove(number int) bool {
	if !b.there(number) {
		return false
	}
	b.entries[number-1].removed = true
	return true
}

func (b *Book) Amount(number int) (int, bool) {
	if !b.there(number) {
		return 0, false
	}
	return b.entries[number-1].cents, true
}

func (b *Book) Balance() int {
	total := 0
	for _, e := range b.entries {
		if !e.removed {
			total += e.cents
		}
	}
	return total
}
