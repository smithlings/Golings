// I AM NOT DONE

// An Account is shared by many request goroutines. Every method takes the
// mutex, so Balance and Withdraw can be called from anywhere. Withdraw
// refuses to overdraw and returns ErrInsufficient instead.
//
// Something learned in an earlier chapter is wrong in this code, so one
// kind of refused request leaves the account unusable for everyone after it.
//
// Done when: an Account from NewAccount keeps working for Withdraw and
// Balance after any call, including one that returns ErrInsufficient.
package account

import (
	"errors"
	"sync"
)

var ErrInsufficient = errors.New("insufficient funds")

// Account is a balance in cents, safe for concurrent use.
type Account struct {
	mu      sync.Mutex
	balance int
}

// NewAccount returns an account holding cents.
func NewAccount(cents int) *Account {
	return &Account{balance: cents}
}

// Balance returns the current balance.
func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

// Withdraw takes cents out of the account.
func (a *Account) Withdraw(cents int) error {
	a.mu.Lock()
	if cents > a.balance {
		return ErrInsufficient
	}
	a.balance -= cents
	a.mu.Unlock()
	return nil
}
