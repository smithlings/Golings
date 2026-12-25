// Wrong: undo takes back the last command, also when that was a friend.

package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

type Expense struct {
	Who    string `json:"who"`
	Amount Cents  `json:"cents"`
	What   string `json:"what"`
}

type Payment struct {
	From, To string
	Amount   Cents
}

// Trip is one journey: who takes part, and who paid for what.
type Trip struct {
	Friends  []string  `json:"friends"`
	Expenses []Expense `json:"expenses"`
	// How many friends there were at the last expense.
	Before int `json:"before"`
}

func (t *Trip) AddFriend(name string) error {
	if name == "" || strings.ContainsFunc(name, unicode.IsSpace) {
		return fmt.Errorf("%q is not a name, use one word", name)
	}
	if slices.Contains(t.Friends, name) {
		return fmt.Errorf("%s is on the list already", name)
	}
	t.Friends = append(t.Friends, name)
	return nil
}

func (t *Trip) AddExpense(e Expense) error {
	if !slices.Contains(t.Friends, e.Who) {
		return fmt.Errorf("%q is not on the list yet, use: trip friend NAME", e.Who)
	}
	if strings.TrimSpace(e.What) == "" || strings.ContainsAny(e.What, "\r\n") {
		return fmt.Errorf("%q does not say in one line what it was for", e.What)
	}
	if e.Amount < 1 || e.Amount > highest {
		return fmt.Errorf("%s is not between 0.01 and 10000", e.Amount)
	}
	t.Expenses = append(t.Expenses, e)
	t.Before = len(t.Friends)
	return nil
}

func (t *Trip) Undo() error {
	if len(t.Expenses) == 0 {
		return errors.New("there is no expense to take back")
	}
	if n := len(t.Friends); n > t.Before {
		t.Friends = t.Friends[:n-1]
		return nil
	}
	t.Expenses = t.Expenses[:len(t.Expenses)-1]
	return nil
}

// Settle returns payments after which everybody has spent the same. The one who
// owes most pays the one who is owed most. One of the two is even after that, so
// there is always at least one payment fewer than there are friends.
func (t *Trip) Settle() []Payment {
	balance := t.balances()
	var out []Payment
	for {
		low, high := 0, 0
		for i, b := range balance {
			if b < balance[low] {
				low = i
			}
			if b > balance[high] {
				high = i
			}
		}
		if len(balance) == 0 || balance[high] == 0 {
			return out
		}
		amount := min(-balance[low], balance[high])
		balance[low] += amount
		balance[high] -= amount
		out = append(out, Payment{From: t.Friends[low], To: t.Friends[high], Amount: amount})
	}
}

// balances returns, for each friend, how much more than a share they have paid.
// Together they are 0. When the total cannot be divided, the cents that are left
// over go to those who have paid most, one each.
func (t *Trip) balances() []Cents {
	paid := make([]Cents, len(t.Friends))
	var total Cents
	for _, e := range t.Expenses {
		paid[slices.Index(t.Friends, e.Who)] += e.Amount
		total += e.Amount
	}
	if len(paid) == 0 {
		return nil
	}
	order := make([]int, len(paid))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return int(paid[b] - paid[a]) })
	share, left := total/Cents(len(paid)), int(total)%len(paid)
	for place, i := range order {
		paid[i] -= share
		if place < left {
			paid[i]--
		}
	}
	return paid
}
