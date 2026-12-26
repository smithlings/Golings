// Wrong: stage 1: the map belongs to the package, so two books share it

package phonebook

// Book is the phone book of a company.
type Book struct{}

var numbers = make(map[string]string) // by name

// New returns an empty book.
func New() *Book {
	return &Book{}
}

// Add puts somebody into the book, or gives them a new number.
func (b *Book) Add(name, number string) {
	numbers[name] = number
}

// Number returns the number of somebody.
func (b *Book) Number(name string) (number string, ok bool) {
	number, ok = numbers[name]
	return number, ok
}

// Len returns how many people are in the book.
func (b *Book) Len() int {
	return len(numbers)
}
