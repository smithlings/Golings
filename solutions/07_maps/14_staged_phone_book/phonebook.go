// The people at the reception of a large company find a colleague's number by name. You write the
// type behind it.
//
// This exercise comes in three stages. The runner shows the next one once the tests of the
// present one pass, and tells you how many lines you changed. Write stage 1 the way you
// would at work, without guessing what comes next.
//
// Done when:
//
//   - New() returns an empty *Book.
//   - Add(name, number) puts somebody into the book. For a name that is there already, the new
//     number takes the place of the old one.
//   - Number(name) returns the number and true, or "" and false for a name that is not in the book.
//   - Len() returns how many people are in the book.
//   - Stages 2 and 3 follow.
//
// Two people never have the same name here, or the same number. Neither is ever empty.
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
	b.remove(name)
	b.set(name, number)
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
	b.remove(name)
}

// Rename gives somebody a new name. It reports whether it did.
func (b *Book) Rename(old, name string) bool {
	number, ok := b.numbers[old]
	if _, taken := b.numbers[name]; !ok || taken && name != old {
		return false
	}
	b.remove(old)
	b.set(name, number)
	return true
}

// Swap lets two people change numbers. It reports whether they did.
func (b *Book) Swap(one, other string) bool {
	first, ok1 := b.numbers[one]
	second, ok2 := b.numbers[other]
	if !ok1 || !ok2 {
		return false
	}
	b.remove(one)
	b.remove(other)
	b.set(one, second)
	b.set(other, first)
	return true
}

// set and remove are the only ones that write into the two maps.

func (b *Book) set(name, number string) {
	b.numbers[name] = number
	b.names[number] = name
}

func (b *Book) remove(name string) {
	delete(b.names, b.numbers[name])
	delete(b.numbers, name)
}
