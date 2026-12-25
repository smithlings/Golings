# Key

## loans.go:23
kind: problem
also: 16, 17, 18
cue: breaking-change
The receipt printer looks its fields up by name, as the comment above the type says,
and after this change there is no "due" any more. A missing field is not an error for
most JSON readers. The printer goes on with an empty date or the year 1, and the first
to notice is a member at the counter.

Nothing in this repository can go red, because the test decodes with the same struct
that wrote the JSON. The old name and the new one can both be sent for a while, until
the printer has been updated. A rename is free only when every reader is in the same
repository and is released together with this code.

## loans.go:77
kind: problem
also: 51, 71, 72, 74, 75, 76, 78, 79
cue: repeated-effect
The description promises two weeks from the moment the button is pressed. This line
adds two weeks to the old date. When the first answer gets lost in the garden and the
member taps again, the loan runs for four weeks. Someone who is 20 days late renews
and is still 6 days late.

d.now().AddDate(0, 0, 14) keeps the promise. It makes a second tap harmless for the
date only: the count of renewals still goes up twice. For that the handler needs a way
to recognise a repeat, such as a key that the website sends with each press. The test
renews on the last day, the one day on which both versions agree. If the promise were
"two weeks more", adding would be right.

## loans.go:93-104
kind: problem
also: 89, 90, 91
cue: handed-out-state
The slice holds pointers to the loans of the desk. The lock is released, and only then
are the loans sorted and written as JSON. A renewal that arrives in between changes a
loan while this handler reads it. That is a data race, and the list can come out in the
wrong order.

It looks correct because there is a lock around the loop. The lock protects the map,
but the loans behind the pointers leave with the slice. A []Loan filled with
append(loans, *l) takes copies, as get does. The tests stay green with -race because
they send one request at a time.

## loans.go:86
kind: fine
cue: unsynchronised-sharing
This also writes a loan after the lock has been released, and it is right. renewed is a
Loan and not a *Loan, filled by renewed = *loan while the lock was held. Nobody else
can see that copy. Writing the answer outside the lock is even better, because a phone
with a bad connection cannot hold up the desk. If the line passed loan, it would have
the same problem as the list that byMember sends.

## loans.go:24
kind: fine
cue: breaking-change
This changes the same JSON as the line above it, and nobody is hurt. The printer looks
its fields up by name and passes over a name it does not know. Adding a field is the
usual way to extend an API. It would be a risk with a reader that refuses unknown
fields, as a Go program with DisallowUnknownFields does.

## loans_test.go:41-49
kind: extra
cue: weak-test
A fair remark. The test renews on the last day only, and there "two weeks from now" and
"two weeks more" give the same date. A renewal a week early, or a second one right after
the first, would have turned it red.

## loans_test.go:51-59
kind: extra
cue: weak-test
Also fair. The list and the renewal are called one after the other, so -race has nothing
to report. Two goroutines, one that renews and one that reads the list, would show the
race.

## loans.go:14
kind: style
The name fortnight tells you the number and not what it is for. loanDays would say more,
and would still be true if the shed chose ten days one day. That is a remark for a quiet
afternoon. In a review with three real problems it only takes attention away from them.
