// Wrong: pays back each expense on its own, so there are far too many payments.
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

func (t *Trip) Settle() []Payment {
	var out []Payment
	for _, e := range t.Expenses {
		for _, f := range t.Friends {
			if share := e.Amount / Cents(len(t.Friends)); f != e.Who && share > 0 {
				out = append(out, Payment{From: f, To: e.Who, Amount: share})
			}
		}
	}
	return out
}
