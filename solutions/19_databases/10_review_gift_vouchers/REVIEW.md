# Review: pay with part of a voucher

A colleague asks for your review. The tests are green, also with `-race`. The whole
change is in `change.diff`, with the line numbers of the new files.

> **Vouchers can be used more than once**
>
> Until now a voucher was good for one purchase, and the shops ticked it off on
> paper. Customers want to spend 12.50 today and keep the rest. The till now takes
> the amount the cashier types off the balance and writes the payment down in a new
> table. The receipt shows the latest payments with the voucher, five at most. Many
> vouchers are given to a whole family as a printed code, so two people can pay with
> the same one in two shops at once. We can never pay out more than was sold.

Comment on what you would want changed before this is merged. A good review finds
the problems and leaves the rest alone: some lines look odd and are fine, and some
could be nicer but are not worth your colleague's time. The runner counts what you
find and also your false alarms.

Write one comment per line, as `file:line` and a sentence that says what goes
wrong for whom, for example `store.go:12 two buyers can get the last ticket`.
Then write yes under the last heading.

## Your comments

vouchers.go:62 two tills can read the same balance, and both payments go through
vouchers.go:66 a negative amount passes this check and puts money on the voucher
vouchers.go:99 returns without closing rows, so the till loses a connection with each full receipt

## Next time

## Ready? Write yes below once your answers are final.
yes
