// Go has no constructors. By convention a function NewX builds a valid X,
// checks its inputs, and returns an error when it cannot:
//
//	func NewPort(n int) (Port, error) {
//		if n < 1 || n > 65535 {
//			return 0, fmt.Errorf("port %d out of range", n)
//		}
//		return Port(n), nil
//	}
//
// Return a pointer (*Account) when the value has methods that modify it,
// or is large, or must not be copied. Lowercase fields are unexported, so
// code outside the package can only reach them through your methods.
//
// Done when: NewAccount returns an error for an empty owner or a negative
// limit, and otherwise an account whose Owner matches and whose Withdraw
// allows the balance down to -limit and no further.
package account

import (
	"errors"
	"fmt"
)

type Account struct {
	owner   string
	limit   int
	balance int
}

func NewAccount(owner string, limit int) (*Account, error) {
	if owner == "" {
		return nil, errors.New("account owner is empty")
	}
	if limit < 0 {
		return nil, fmt.Errorf("overdraft limit %d is negative", limit)
	}
	return &Account{owner: owner, limit: limit}, nil
}

func (a *Account) Owner() string { return a.owner }

// Withdraw takes amount out, allowing the balance to go down to -limit.
func (a *Account) Withdraw(amount int) bool {
	if a.balance-amount < -a.limit {
		return false
	}
	a.balance -= amount
	return true
}
