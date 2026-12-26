Hints for this exercise, from far to near. Take one at a time.

## Make the second statement fail
Run the test and look at the balances after a failed transfer. Ask what the
first statement had already done.

## Statements through db are independent
Each call on db commits by itself, so the credit stays even when the debit
fails. A transaction groups the two, and everything inside it must go through
the tx, not db.

## BeginTx, defer Rollback, then Commit
Start a transaction with BeginTx and defer its Rollback, which is harmless
after a commit. Run both updates on tx, return early on an error, and call
Commit at the end, returning its error. An UPDATE whose WHERE matches nothing
succeeds, so look at how many rows each one changed.
