// I AM NOT DONE

// Last week a refactor broke the free-shipping rule for remote regions and
// every test still passed. The tests never ran that branch, so they could
// not notice. Before trusting a test file, ask which lines it actually
// runs. The go tool can count them and mark each line run or not run; the
// chapter README shows how, and how to open the result as a coloured page.
// In -func output each function gets a percentage; in the HTML page, red
// lines never ran.
//
// check_test.go grades this exercise. It measures how much of fee.go your
// TestFee runs, then runs TestFee against three broken copies of Fee (the
// fee_mutant*.go files). Covering a line is not testing it: each broken
// copy must make TestFee fail.
//
// Done when: (edit fee_test.go) TestFee covers every statement of Fee and
// fails on each of the three broken copies.
package untestedbranch
