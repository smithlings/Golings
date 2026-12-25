// Sound: both maps point to the same person, so a swap changes two numbers

package phonebook

// Book is the phone book of a company.
type Book struct {
	byName, byNumber map[string]*person
}

type person struct{ name, number string }

// New returns an empty book.
func New() *Book {
	return &Book{byName: map[string]*person{}, byNumber: map[string]*person{}}
}

// Add puts somebody into the book, or gives them a new number.
func (b *Book) Add(name, number string) {
	b.Remove(name)
	p := &person{name, number}
	b.byName[name], b.byNumber[number] = p, p
}

// Number returns the number of somebody.
func (b *Book) Number(name string) (number string, ok bool) {
	if p, ok := b.byName[name]; ok {
		return p.number, true
	}
	return "", false
}

// Name returns who has a number.
func (b *Book) Name(number string) (name string, ok bool) {
	if p, ok := b.byNumber[number]; ok {
		return p.name, true
	}
	return "", false
}

// Len returns how many people are in the book.
func (b *Book) Len() int { return len(b.byName) }

// Remove takes somebody out of the book.
func (b *Book) Remove(name string) {
	if p, ok := b.byName[name]; ok {
		delete(b.byName, p.name)
		delete(b.byNumber, p.number)
	}
}

// Rename gives somebody a new name. It reports whether it did.
func (b *Book) Rename(old, name string) bool {
	p, ok := b.byName[old]
	if other, taken := b.byName[name]; !ok || taken && other != p {
		return false
	}
	delete(b.byName, old)
	p.name = name
	b.byName[name] = p
	return true
}

// Swap lets two people change numbers. It reports whether they did.
func (b *Book) Swap(one, other string) bool {
	p, q := b.byName[one], b.byName[other]
	if p == nil || q == nil {
		return false
	}
	p.number, q.number = q.number, p.number
	b.byNumber[p.number], b.byNumber[q.number] = p, q
	return true
}
