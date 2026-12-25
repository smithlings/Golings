package twophones

import (
	"bytes"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// message returns what a phone sends now.
func message(t *testing.T, from *List) []byte {
	t.Helper()
	m, err := from.Message()
	if err != nil {
		t.Fatalf("Message: %v", err)
	}
	return m
}

func receive(t *testing.T, to *List, m []byte) {
	t.Helper()
	if err := to.Receive(m); err != nil {
		t.Fatalf("Receive: %v\nthe message was %s", err, m)
	}
}

// meet is two phones near each other: both write a message, and then both read one.
func meet(t *testing.T, a, b *List) {
	t.Helper()
	fromA, fromB := message(t, a), message(t, b)
	receive(t, b, fromA)
	receive(t, a, fromB)
}

// want checks the list on one phone, given as "bread milk".
func want(t *testing.T, story, phone string, l *List, items string) {
	t.Helper()
	if got := l.Items(); !slices.Equal(got, strings.Fields(items)) {
		t.Errorf("%s\n%s's phone shows %q, want %q", story, phone, got, strings.Fields(items))
	}
}

func TestOnePhone(t *testing.T) {
	anna := New("anna")
	want(t, "Nobody has added anything.", "Anna", anna, "")
	anna.Add("milk")
	anna.Add("bread")
	anna.Add("milk")
	want(t, "Anna adds milk, bread and milk.", "Anna", anna, "bread milk")
	anna.Remove("milk")
	anna.Remove("tea")
	want(t, "Then she removes milk, and tea, which is not there.", "Anna", anna, "bread")
	anna.Add("milk")
	want(t, "Then she adds milk again.", "Anna", anna, "bread milk")
}

func TestTwoPhonesMeet(t *testing.T) {
	anna, ben := New("anna"), New("ben")
	anna.Add("milk")
	ben.Add("bread")
	ben.Add("milk")
	fromBen := message(t, ben)
	meet(t, anna, ben)
	story := "Anna adds milk, Ben adds bread and milk, and they meet."
	want(t, story, "Anna", anna, "bread milk")
	want(t, story, "Ben", ben, "bread milk")
	if t.Failed() {
		t.Logf("Ben's message to Anna was %s", fromBen)
	}
}

func TestRemovedStaysRemoved(t *testing.T) {
	anna, ben := New("anna"), New("ben")
	anna.Add("milk")
	anna.Add("bread")
	meet(t, anna, ben)
	anna.Remove("milk")
	meet(t, anna, ben)
	story := "Anna adds milk and bread. They meet, Anna removes milk, and they meet again."
	want(t, story, "Anna", anna, "bread")
	want(t, story, "Ben", ben, "bread")
	meet(t, anna, ben)
	want(t, story+" And once more.", "Anna", anna, "bread")
}

func TestAddedAgain(t *testing.T) {
	anna, ben := New("anna"), New("ben")
	anna.Add("milk")
	meet(t, anna, ben)
	ben.Remove("milk")
	meet(t, anna, ben)
	anna.Add("milk")
	meet(t, anna, ben)
	story := "Anna adds milk, Ben hears of it and removes it, Anna hears of that and adds milk again. They meet."
	want(t, story, "Anna", anna, "milk")
	want(t, story, "Ben", ben, "milk")
}

// In each of these, somebody adds milk while somebody else, who has not heard of it, removes milk.
func TestRemovedWithoutKnowing(t *testing.T) {
	tests := []struct {
		story string
		anna  string // what Anna does with milk after they have met: + adds, - removes
		ben   string
	}{
		{"Anna removes milk. Ben, who still has it on his list, adds it.", "-", "+"},
		{"Anna removes milk, adds it and removes it. Ben adds it.", "-+-", "+"},
		{"Anna removes milk. Ben removes it too, and then he adds it.", "-", "-+"},
		{"Anna removes and adds milk three times and removes it. Ben removes it and adds it.", "-+-+-+-", "-+"},
	}
	for _, tt := range tests {
		// The order makes no difference, because neither hears of the other.
		for _, benFirst := range []bool{false, true} {
			anna, ben := New("anna"), New("ben")
			anna.Add("milk")
			meet(t, anna, ben)
			play := func(l *List, moves string) {
				for _, move := range moves {
					if move == '+' {
						l.Add("milk")
					} else {
						l.Remove("milk")
					}
				}
			}
			if benFirst {
				play(ben, tt.ben)
				play(anna, tt.anna)
			} else {
				play(anna, tt.anna)
				play(ben, tt.ben)
			}
			meet(t, anna, ben)
			story := "Both have milk. " + tt.story + " They meet. Anna did not know of Ben's last Add."
			want(t, story, "Anna", anna, "milk")
			want(t, story, "Ben", ben, "milk")
			if t.Failed() {
				return
			}
		}
	}
}

func TestBothRemove(t *testing.T) {
	anna, ben := New("anna"), New("ben")
	anna.Add("milk")
	ben.Add("milk")
	meet(t, anna, ben)
	anna.Remove("milk")
	ben.Remove("milk")
	meet(t, anna, ben)
	story := "Both add milk and meet. Both remove it, and meet."
	want(t, story, "Anna", anna, "")
	want(t, story, "Ben", ben, "")
}

func TestOldMessage(t *testing.T) {
	anna, ben := New("anna"), New("ben")
	anna.Add("milk")
	old := message(t, anna)
	receive(t, ben, old)
	ben.Remove("milk")
	ben.Add("tea")
	receive(t, ben, old)
	want(t, "Ben gets a message with milk, removes milk and adds tea. The same message comes again.", "Ben", ben, "tea")

	anna.Remove("milk")
	anna.Add("milk")
	receive(t, anna, old)
	receive(t, ben, message(t, anna))
	want(t, "Then Anna removes milk and adds it again, and Ben hears of it.", "Ben", ben, "milk tea")
	receive(t, ben, old)
	want(t, "Then the first message comes a third time.", "Ben", ben, "milk tea")
}

// Nobody knew of both Adds, but each of them was known to somebody who removed milk.
func TestEachRemovesTheirOwn(t *testing.T) {
	anna, ben := New("anna"), New("ben")
	anna.Add("milk")
	ben.Add("milk")
	anna.Remove("milk")
	ben.Remove("milk")
	meet(t, anna, ben)
	story := "Anna and Ben each add milk and remove it again. Only then do they meet for the first time."
	want(t, story, "Anna", anna, "")
	want(t, story, "Ben", ben, "")
}

// The news that milk is off the list can be faster than the news that it was on.
func TestOvertaken(t *testing.T) {
	anna, ben := New("anna"), New("ben")
	anna.Add("milk")
	old := message(t, anna)
	anna.Remove("milk")
	receive(t, ben, message(t, anna))
	receive(t, ben, old)
	want(t, "Anna adds milk, writes a message, removes milk and writes another. Ben gets the second one first.", "Ben", ben, "")
}

func TestThroughAThirdPhone(t *testing.T) {
	anna, ben, carl := New("anna"), New("ben"), New("carl")
	anna.Add("milk")
	anna.Add("bread")
	meet(t, anna, ben)
	meet(t, anna, carl)
	ben.Remove("milk")
	carl.Add("tea")
	meet(t, ben, carl)
	meet(t, carl, anna)
	story := "All have milk and bread. Ben removes milk, Carl adds tea, Ben meets Carl, and then Carl meets Anna."
	want(t, story, "Anna", anna, "bread tea")
	want(t, story, "Carl", carl, "bread tea")

	// Eva hears of all this from Dora only.
	dora, eva := New("dora"), New("eva")
	eva.Add("jam")
	meet(t, dora, anna)
	meet(t, dora, eva)
	want(t, story+" Dora meets Anna, and then Eva, who has added jam.", "Eva", eva, "bread jam tea")

	anna, ben, carl = New("anna"), New("ben"), New("carl")
	anna.Add("milk")
	ben.Add("milk")
	fromAnna := message(t, anna)
	receive(t, carl, fromAnna)
	receive(t, carl, message(t, ben))
	carl.Remove("milk")
	ben.Remove("milk")
	receive(t, ben, fromAnna)
	want(t, "Anna and Ben add milk. Ben removes it, and then he hears of Anna's.", "Ben", ben, "milk")
	meet(t, ben, carl)
	story = "Anna and Ben add milk. Carl hears of both and removes milk. Ben, who knows only of his own, removes it too. Then he hears of Anna's, and meets Carl."
	want(t, story, "Ben", ben, "")
	want(t, story, "Carl", carl, "")
}

func TestCutOff(t *testing.T) {
	anna, ben := New("anna"), New("ben")
	anna.Add("milk")
	anna.Add("bread")
	meet(t, anna, ben)
	anna.Remove("milk")
	anna.Add("tea")
	whole := message(t, anna)
	for n := range len(bytes.TrimSpace(whole)) {
		if err := ben.Receive(whole[:n]); err == nil {
			t.Fatalf("a message was cut off after %d of %d bytes, and Receive returned no error:\n%s", n, len(whole), whole[:n])
		}
		want(t, fmt.Sprintf("Ben has bread and milk. A message is cut off after %d bytes.", n), "Ben", ben, "bread milk")
		if t.Failed() {
			return
		}
	}
	receive(t, ben, whole)
	want(t, "Then the whole message arrives.", "Ben", ben, "bread tea")
}

// Everybody hears of each change before the next one. Then it is as if there were only one list.
func TestAlwaysInTouch(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	phones := []*List{New("anna"), New("ben"), New("carl")}
	one := map[string]bool{}
	for range 100 {
		item := []string{"bread", "milk", "tea"}[random.IntN(3)]
		who, change := random.IntN(3), "adds"
		if random.IntN(2) == 0 {
			phones[who].Add(item)
			one[item] = true
		} else {
			phones[who].Remove(item)
			delete(one, item)
			change = "removes"
		}
		m := message(t, phones[who])
		names := []string{"Anna", "Ben", "Carl"}
		story := fmt.Sprintf("All phones hear of each change at once. The last one: %s %s %s.", names[who], change, item)
		for i, l := range phones {
			receive(t, l, m)
			want(t, story, names[i], l, strings.Join(slices.Sorted(maps.Keys(one)), " "))
		}
		if t.Failed() {
			return
		}
	}
}

// Whoever met whom, and in which order: after a round in which all meet, all show the same.
func TestAllAgreeInTheEnd(t *testing.T) {
	for seed := range uint64(50) {
		random := rand.New(rand.NewPCG(seed, 7))
		phones := []*List{New("anna"), New("ben"), New("carl")}
		for range 30 {
			who, item := random.IntN(3), []string{"bread", "milk"}[random.IntN(2)]
			switch random.IntN(3) {
			case 0:
				phones[who].Add(item)
			case 1:
				phones[who].Remove(item)
			case 2:
				receive(t, phones[(who+1+random.IntN(2))%3], message(t, phones[who]))
			}
		}
		for range 2 {
			meet(t, phones[0], phones[1])
			meet(t, phones[1], phones[2])
		}
		a, b, c := phones[0].Items(), phones[1].Items(), phones[2].Items()
		if !slices.Equal(a, b) || !slices.Equal(b, c) {
			t.Fatalf("after many changes all have met, and the phones show %q, %q and %q", a, b, c)
		}
	}
}
