The more structured design wins this time, and the change shows why.

{b} keeps what it knows about a status in one row: the name and the answer
to CanCancel. Adding Refunded is one constant and one row. All and Parse
just walk the table, so they cannot disagree with String, and the test
that every named status is listed passes without anyone having to keep it
in mind.

{a} keeps the same knowledge in switches, and Go does not check a switch
for a missing case. The change needs two new facts that a switch cannot
give: the list of all statuses and a way to look one up by name. So {a} adds
a slice that repeats the constants, and Refunded must now be added in three
places: the constant, the String switch and the slice. Forget the slice and
the drop-down silently loses a status. Forget the switch and it shows up as
"unknown". The bug in the exercise, a missing case, is this same mistake
made one step earlier.

{a} is the better start when statuses differ in what they do, not in what
they are called. Say a paid order must charge the card, a shipped one must
send a tracking mail, and a refunded one must call the bank. Each of those
is a different block of code, and a switch lets you read them in one place
with the control flow in plain sight. A table of functions would hide it,
and the data in {b}'s rows would be the smallest part of the problem.

Neither is wrong. Two answers per status fit in a row. A different piece of
code per status fits in a switch. Ask what the next status will need.
