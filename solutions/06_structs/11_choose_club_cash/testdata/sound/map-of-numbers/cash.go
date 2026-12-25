// Sound: a map from the number to the cents, which Add makes when it is nil.

package clubcash

type Book struct {
	cents map[int]int
	last  int
}

func (b *Book) Add(cents int) int {
	if b.cents == nil {
		b.cents = map[int]int{}
	}
	b.last++
	b.cents[b.last] = cents
	return b.last
}

func (b *Book) Change(number, cents int) bool {
	if _, ok := b.cents[number]; !ok {
		return false
	}
	b.cents[number] = cents
	return true
}

func (b *Book) Remove(number int) bool {
	_, ok := b.cents[number]
	delete(b.cents, number)
	return ok
}

func (b *Book) Amount(number int) (int, bool) { c, ok := b.cents[number]; return c, ok }

func (b *Book) Balance() (sum int) {
	for _, c := range b.cents {
		sum += c
	}
	return sum
}
