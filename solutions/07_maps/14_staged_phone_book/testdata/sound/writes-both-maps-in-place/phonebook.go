// Sound: each method knows which two entries it has to change

package phonebook

// Book is the phone book of a company.
type Book struct {
	numbers map[string]string // by name
	names   map[string]string // by number
}

// New returns an empty book.
func New() *Book {
	return &Book{numbers: make(map[string]string), names: make(map[string]string)}
}

// Add puts somebody into the book, or gives them a new number.
func (b *Book) Add(name, number string) {
	if old, ok := b.numbers[name]; ok {
		delete(b.names, old)
	}
	b.numbers[name] = number
	b.names[number] = name
}

// Number returns the number of somebody.
func (b *Book) Number(name string) (number string, ok bool) {
	number, ok = b.numbers[name]
	return number, ok
}

// Len returns how many people are in the book.
func (b *Book) Len() int {
	return len(b.numbers)
}

// Name returns who has a number.
func (b *Book) Name(number string) (name string, ok bool) {
	name, ok = b.names[number]
	return name, ok
}

// Remove takes somebody out of the book.
func (b *Book) Remove(name string) {
	delete(b.names, b.numbers[name])
	delete(b.numbers, name)
}

// Rename gives somebody a new name. It reports whether it did.
func (b *Book) Rename(old, name string) bool {
	number, ok := b.numbers[old]
	if !ok || name == old {
		return ok
	}
	if _, taken := b.numbers[name]; taken {
		return false
	}
	delete(b.numbers, old)
	b.numbers[name] = number
	b.names[number] = name
	return true
}

// Swap lets two people change numbers. It reports whether they did.
func (b *Book) Swap(one, other string) bool {
	first, ok1 := b.numbers[one]
	second, ok2 := b.numbers[other]
	if !ok1 || !ok2 {
		return false
	}
	b.numbers[one], b.numbers[other] = second, first
	b.names[second], b.names[first] = one, other
	return true
}
