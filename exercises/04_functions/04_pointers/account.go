// I AM NOT DONE

// Go passes every argument by value: the function gets a copy. To let a
// function change the caller's variable, pass a pointer to it. &x takes
// the address of x, and *p reads or writes the value p points at.
//
//	func Swap(a, b *string) { *a, *b = *b, *a } // writes through the pointers
//	first, second := "ada", "grace"
//	Swap(&first, &second)                       // first is now "grace"
//
// Assigning to the pointer itself (p = ...) only changes the local copy
// of the address, never the caller's variable.
//
// TODO:
//  1. Deposit changes a copy of the account. Make it change the caller's
//     account instead. (Fields are reached the same way through a
//     pointer: a.Balance.)
//  2. Reset is meant to zero the caller's counter, but it only changes
//     its own copy of the pointer: new(int) is a pointer to a new 0. Make it zero the
//     caller's counter.
//
// Done when: Deposit(&acct, 500) adds 500 to the Account's Balance, and
// Reset(&failures) sets failures to 0.
package account

type Account struct {
	Owner   string
	Balance int // cents
}

func Deposit(a Account, cents int) {
	a.Balance += cents
}

func Reset(counter *int) {
	counter = new(int)
}
