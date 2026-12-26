package clubcash

import "testing"

func wantSums(t *testing.T, b *Book, balance, open int, after string) {
	t.Helper()
	if b.Balance() != balance || b.Open() != open {
		t.Errorf("after %s: Balance() = %d and Open() = %d, want %d and %d", after, b.Balance(), b.Open(), balance, open)
	}
}

func TestOpenEntries(t *testing.T) {
	var b Book
	b.Add(5000)
	card, late := b.AddOpen(1200), b.AddOpen(300)
	if card != 2 || late != 3 {
		t.Errorf("AddOpen returned the numbers %d and %d, want 2 and 3", card, late)
	}
	wantSums(t, &b, 5000, 1500, "one entry and two open ones")
	b.Change(card, 1000)
	wantSums(t, &b, 5000, 1300, "correcting an open entry from 1200 to 1000")
	if !b.Arrived(card) || b.Arrived(card) || b.Arrived(1) || b.Arrived(9) {
		t.Error("Arrived has to return true for an open entry, and false for one that has arrived, was never open, or does not exist")
	}
	wantSums(t, &b, 6000, 300, "the arrival of 1000")
	b.Change(card, 900)
	wantSums(t, &b, 5900, 300, "correcting that entry to 900")
	b.Remove(late)
	wantSums(t, &b, 5900, 0, "removing the open entry")
	b.Remove(card)
	wantSums(t, &b, 5000, 0, "removing the entry that had arrived")
	if got := b.Add(1); got != 4 {
		t.Errorf("Add = %d, want 4", got)
	}
}
