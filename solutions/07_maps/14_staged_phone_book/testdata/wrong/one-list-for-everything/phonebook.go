// Wrong: stage 2: one list, and Number and Name both walk through it

package phonebook

type person struct{ name, number string }

// Book is the phone book of a company.
type Book struct{ people []person }

// New returns an empty book.
func New() *Book { return &Book{} }

func (b *Book) at(name string) int {
	for i, p := range b.people {
		if p.name == name {
			return i
		}
	}
	return -1
}

// Add puts somebody into the book, or gives them a new number.
func (b *Book) Add(name, number string) {
	if i := b.at(name); i >= 0 {
		b.people[i].number = number
		return
	}
	b.people = append(b.people, person{name, number})
}

// Number returns the number of somebody.
func (b *Book) Number(name string) (string, bool) {
	if i := b.at(name); i >= 0 {
		return b.people[i].number, true
	}
	return "", false
}

// Name returns who has a number.
func (b *Book) Name(number string) (string, bool) {
	for _, p := range b.people {
		if p.number == number {
			return p.name, true
		}
	}
	return "", false
}

// Len returns how many people are in the book.
func (b *Book) Len() int { return len(b.people) }

// Remove takes somebody out of the book.
func (b *Book) Remove(name string) {
	if i := b.at(name); i >= 0 {
		b.people = append(b.people[:i], b.people[i+1:]...)
	}
}

// Rename gives somebody a new name.
func (b *Book) Rename(old, name string) bool {
	i, j := b.at(old), b.at(name)
	if i < 0 || j >= 0 && i != j {
		return false
	}
	b.people[i].name = name
	return true
}

// Swap lets two people change numbers.
func (b *Book) Swap(one, other string) bool {
	i, j := b.at(one), b.at(other)
	if i < 0 || j < 0 {
		return false
	}
	b.people[i].number, b.people[j].number = b.people[j].number, b.people[i].number
	return true
}
