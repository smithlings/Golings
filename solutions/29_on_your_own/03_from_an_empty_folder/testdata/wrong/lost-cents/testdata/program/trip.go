// Wrong: the cents that are left over stay with the one who paid.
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
		return fmt.Errorf("%s is not on the list yet, use: trip friend %s", e.Who, e.Who)
	}
	t.Expenses = append(t.Expenses, e)
	return nil
}

func (t *Trip) Undo() error {
	if len(t.Expenses) == 0 {
		return errors.New("there is no expense to take back")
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
		if len(balance) == 0 || balance[high] == 0 || balance[low] == 0 {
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
	share := total / Cents(len(paid))
	for _, i := range order {
		paid[i] -= share
	}
	return paid
}
