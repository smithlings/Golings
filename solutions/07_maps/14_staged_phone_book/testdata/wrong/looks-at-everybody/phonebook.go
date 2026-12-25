// Wrong: stage 2: right, but each call goes through the whole book

package phonebook

// Book is the phone book of a company.
type Book struct {
	numbers map[string]string // by name
}

// New returns an empty book.
func New() *Book {
	return &Book{numbers: make(map[string]string)}
}

// Add puts somebody into the book, or gives them a new number.
func (b *Book) Add(name, number string) {
	b.numbers[name] = number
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
	for name, n := range b.numbers {
		if n == number {
			return name, true
		}
	}
	return "", false
}
