// A café has two tills. Since the second one came, "void" in the garden takes things off the bill
// at the counter. And the display for the guests says 0.00 all day, on both. Fill in PREDICT.md
// first.
//
// You can use a method without calling it. There are two ways to write it:
//
//	desk := Table{Length: 160}
//	a := desk.Area   // a func() int, for this desk
//	b := Table.Area  // a func(Table) int, for the table that you give it
//	a()              // the same as desk.Area()
//	b(desk)          // the same as desk.Area()
//
// Take the first when the table is known now, and the second when it comes later. For a
// method with a pointer receiver, the second is written (*Table).Paint.
//
// TODO:
//  1. Make every key work at the till where it is pressed.
//  2. Repair the display. Display returns a function, and the screen calls it four times
//     a second.
//
// Done when:
//
//   - Each Key in Keys has a Label and a Press. key.Press(till) changes that Till and no
//     other, also not Counter.
//   - "coffee" adds 280 cents, "cake" adds 350, "void" takes back what was typed last at this
//     till, and "clear" starts the next guest at 0. On an empty Till, "void" does nothing.
//   - The function that Display(till) returns gives the total of that Till at the moment
//     when it is called, such as "6.30". It is asked for once, in the morning.
package tillkeys

import "fmt"

// Till adds up what one guest pays.
type Till struct {
	cents []int
}

func (t *Till) Add(cents int) { t.cents = append(t.cents, cents) }

func (t *Till) Void() { t.cents = t.cents[:max(0, len(t.cents)-1)] }

func (t *Till) Clear() { t.cents = nil }

// Total is the sum as text. %02d has at least 2 digits, with a 0 in front: 5 is 05.
func (t Till) Total() string {
	sum := 0
	for _, c := range t.cents {
		sum += c
	}
	return fmt.Sprintf("%d.%02d", sum/100, sum%100)
}

// Key is one key of a till.
type Key struct {
	Label string
	Press func(till *Till)
}

// Counter is the till next to the door. For years it was the only one.
var Counter Till

// Keys are the keys of every till.
var Keys = []Key{
	{"coffee", func(till *Till) { till.Add(280) }},
	{"cake", func(till *Till) { till.Add(350) }},
	{"void", (*Till).Void},
	{"clear", (*Till).Clear},
}

// Display returns the text for the screen that the guest sees.
func Display(till *Till) func() string {
	// till.Total would copy the Till now, because Total has a value receiver.
	return func() string { return till.Total() }
}
