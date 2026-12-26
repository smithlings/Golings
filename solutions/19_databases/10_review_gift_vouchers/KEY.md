# Key

## vouchers.go:62
kind: problem
also: 61, 63, 64, 69, 70, 71, 72, 74, 75
cue: check-then-act
The balance is read here, before the transaction begins, and the new one is worked out in
Go. When two people pay 40.00 each from a voucher of 50.00 at the same moment, both read
50.00. Both payments pass the check, both write 10.00, and the shops have given away
80.00 of goods.

There is a transaction, so the function looks safe. It ties the two writes together and
says nothing about a read that came before it. One statement does the job: UPDATE vouchers
SET balance = balance - ? WHERE code = ? AND balance >= ?, and then a look at
RowsAffected. Moving the read into the transaction is not enough on every database. On
one that only shows committed rows, both can still read 50.00.

## vouchers.go:66
kind: problem
also: 60, 67, 78
cue: number-edges
The amount comes as the cashier typed it. With -20.00 the check asks whether -20.00 is
more than the balance, says no, and the subtraction adds 20.00. The comment on Sell
promises that the balance can only go down from there.

A minus sign is not far-fetched at a till, where people know it from returns. The check
guards the upper end, and that is the end everybody thinks of. Ask for cents <= 0 as well,
since an amount of 0 only leaves an empty line on the receipt. The line would be enough
if the caller had promised a positive amount, but the comment says it passes on what was
typed.

## vouchers.go:98-100
kind: problem
also: 85, 86, 87, 88, 90, 91, 92, 93, 94, 95, 101, 102
cue: unclosed-resource
When the fifth use is found, the function returns past the rows.Close() at the bottom. The
rows stay open and keep their connection. The context lives until the evening, so nothing
else closes them. A till has four connections: the fourth full receipt takes the last one,
and the next customer waits for ever.

With fewer than five uses the loop runs to its end, and all is well. The test has two, and
so does every new voucher. A defer rows.Close() right after the error check covers every
way out, also the one when Scan fails. LIMIT 5 in the query would make the early return
unnecessary.

## vouchers.go:73
kind: fine
cue: discarded-error
This also runs after a successful Commit, and its error is thrown away. Both are as they
should be. After Commit the transaction is over, so Rollback changes nothing and returns
sql.ErrTxDone. On every early return it gives the connection back. If Rollback fails after
an error, the first error is the one worth reporting. The Commit is different: its error
must be returned, and it is.

## vouchers.go:103
kind: fine
cue: discarded-error
Asking rows for an error after closing them looks too late. It is not: Close keeps the
error that ended the loop, and Err still returns it. If the connection drops halfway, the
caller hears about it. With return uses, nil here, half a list would look like a whole
one. With a deferred Close this line can stay as it is.

## vouchers_test.go:36-47
kind: extra
cue: weak-test
A fair remark. The test pays one amount that fits and one that is too high, one after the
other. It never tries 0 or a negative amount, and never two payments at once. Those are the
two ways in which this function goes wrong.

## vouchers_test.go:49-60
kind: extra
cue: weak-test
Also fair. Two uses never fill a receipt, so the return in the middle of the loop is never
taken. A test with six uses and a pool of one connection would hang on the next call and
show the leak.

## vouchers.go:33
kind: extra
cue: number-edges
A fair remark. CURRENT_DATE in SQLite is the date in UTC. A shop in Sydney that sells a
book at nine in the morning prints yesterday on the receipt, and in London it happens in
the first hour of a summer day. Store the moment, and turn it into a day in the time zone
of the shop when you print it.

## vouchers.go:31
kind: extra
cue: number-edges
A fair remark, although the line is older than the change. Nothing in the table says that
a balance may not go below zero. With CHECK (balance >= 0) the database would refuse such
a write, whichever program sends it. It backs up the rule and does not replace the repair:
two payments that both write 10.00 pass the CHECK.

## vouchers.go:32
kind: style
An index on code would let the database find the uses without reading the whole table. It
is a good idea for later and changes no answer. A chain of bookshops needs years to fill
this table to a size where somebody notices.
