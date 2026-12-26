package phonebook

import "testing"

// number checks what the book says about a name. want is "" for somebody who is not in it.
func number(t *testing.T, when string, b *Book, name, want string) {
	t.Helper()
	if got, ok := b.Number(name); got != want || ok != (want != "") {
		t.Errorf("%s: Number(%q) = %q, %v; want %q, %v", when, name, got, ok, want, want != "")
	}
}

func length(t *testing.T, when string, b *Book, want int) {
	t.Helper()
	if got := b.Len(); got != want {
		t.Errorf("%s: Len() = %d, want %d", when, got, want)
	}
}

func TestEmptyBook(t *testing.T) {
	b := New()
	number(t, "in a new book", b, "Ada", "")
	length(t, "in a new book", b, 0)
}

func TestAdd(t *testing.T) {
	b := New()
	b.Add("Ada", "201")
	b.Add("Ben", "202")
	number(t, "after Ada 201 and Ben 202", b, "Ada", "201")
	number(t, "after Ada 201 and Ben 202", b, "Ben", "202")
	number(t, "after Ada 201 and Ben 202", b, "ada", "")
	length(t, "after Ada 201 and Ben 202", b, 2)
}

func TestNewNumber(t *testing.T) {
	b := New()
	b.Add("Ada", "201")
	b.Add("Ada", "300")
	number(t, "Ada had 201 and got 300", b, "Ada", "300")
	length(t, "Ada had 201 and got 300", b, 1)
}

func TestTwoBooks(t *testing.T) {
	one, other := New(), New()
	one.Add("Ada", "201")
	number(t, "Ada was added to another book", other, "Ada", "")
	length(t, "Ada was added to another book", other, 0)
}
