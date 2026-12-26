package clubcash

import (
	"math/rand/v2"
	"testing"
)

func wantBalance(t *testing.T, b *Book, want int, after string) {
	t.Helper()
	if got := b.Balance(); got != want {
		t.Errorf("after %s: Balance() = %d, want %d", after, got, want)
	}
}

func TestAdd(t *testing.T) {
	var b, other Book
	wantBalance(t, &b, 0, "nothing at all")
	for i, cents := range []int{5000, -1240, 0, 300} {
		if got := b.Add(cents); got != i+1 {
			t.Errorf("Add(%d) = %d, want the number %d", cents, got, i+1)
		}
	}
	wantBalance(t, &b, 4060, "adding 5000, -1240, 0 and 300")
	if got := other.Add(100); got != 1 {
		t.Errorf("the first entry of another book has the number %d, want 1", got)
	}
	wantBalance(t, &other, 100, "adding 100 to another book")
}

func TestChange(t *testing.T) {
	var b Book
	b.Add(5000)
	rent := b.Add(-1240)
	if !b.Change(rent, -1420) {
		t.Fatalf("Change(%d, -1420) = false, want true", rent)
	}
	wantBalance(t, &b, 3580, "5000 and -1240, and changing -1240 to -1420")
	b.Change(rent, -1420)
	wantBalance(t, &b, 3580, "changing the same entry to -1420 once more")
	b.Change(rent, 0)
	wantBalance(t, &b, 5000, "changing it to 0")
	if cents, ok := b.Amount(rent); cents != 0 || !ok {
		t.Errorf("after changing entry %d to 0: Amount(%d) = %d, %v; want 0, true", rent, rent, cents, ok)
	}
	b.Change(rent, 70)
	wantBalance(t, &b, 5070, "changing it from 0 to 70")
}

func TestRemove(t *testing.T) {
	var b Book
	b.Add(5000)
	b.Add(700)
	b.Add(80)
	if !b.Remove(3) || !b.Remove(1) {
		t.Fatal("Remove returned false for an entry of the book, want true")
	}
	wantBalance(t, &b, 700, "adding 5000, 700 and 80, and removing the first and the last")
	if got := b.Add(9); got != 4 {
		t.Errorf("Add after removing entries 1 and 3 = %d, want 4: a number is never given out again", got)
	}
	if cents, ok := b.Amount(2); cents != 700 || !ok {
		t.Errorf("Amount(2) = %d, %v; want 700, true", cents, ok)
	}
}

func TestNoSuchEntry(t *testing.T) {
	var b Book
	b.Add(5000)
	b.Add(700)
	b.Remove(1)
	for _, number := range []int{1, 0, -1, 3} {
		if b.Change(number, 60) || b.Remove(number) {
			t.Errorf("Change or Remove for entry %d returned true, and it is not in the book", number)
		}
		if cents, ok := b.Amount(number); cents != 0 || ok {
			t.Errorf("Amount(%d) = %d, %v, and it is not in the book; want 0, false", number, cents, ok)
		}
		wantBalance(t, &b, 700, "asking for an entry that is not in the book")
	}
}

// A year with many corrections. The test keeps a list of its own.
func TestWholeYear(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	var b Book
	var amounts []int // amounts[i] belongs to entry i+1
	var there []bool
	for step := range 2000 {
		cents := random.IntN(20001) - 10000
		if len(amounts) == 0 || random.IntN(3) == 0 {
			b.Add(cents)
			amounts, there = append(amounts, cents), append(there, true)
		} else if i := random.IntN(len(amounts)); random.IntN(4) == 0 {
			if got := b.Remove(i + 1); got != there[i] {
				t.Fatalf("step %d: Remove(%d) = %v, want %v", step, i+1, got, there[i])
			}
			there[i] = false
		} else {
			if got := b.Change(i+1, cents); got != there[i] {
				t.Fatalf("step %d: Change(%d, %d) = %v, want %v", step, i+1, cents, got, there[i])
			}
			amounts[i] = cents
		}
		want := 0
		for i, cents := range amounts {
			if there[i] {
				want += cents
			}
		}
		if got := b.Balance(); got != want {
			t.Fatalf("step %d of a year with many corrections: Balance() = %d, want %d", step, got, want)
		}
	}
}
