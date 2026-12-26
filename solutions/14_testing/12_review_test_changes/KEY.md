# Key

## reminders_test.go:32
kind: problem
also: reminders.go:31-32
cue: number-edges
The old line was right. 205 cents are 2.05 in every shop, and the letter says 2.5, which reads as
2.50. The test has been red since Monday because the letter has been wrong since Monday: %d.%d in
Letter drops the 0 of 05. The change copies what the code prints into the test, and from now on the
test defends the mistake.

A test that turns red says that the code and the expectation differ. It does not say which of them is
right. Ask somebody or something that is not the code, here the 205 cents in the same line. If the
library had decided to write fees another way, a new expectation would be just right.

## reminders_test.go:44-45
kind: problem
also: reminders.go:24-30
cue: error-identity
There is still an error, but another one. Since Monday Letter looks for the town first, and an
empty address has none, so the check for ErrNoAddress is never reached. The comment on
ErrNoAddress says what hangs on it: those members are phoned. Ben gets no letter and no call.

The old test was strict because the program is. When callers only ask whether something went wrong,
err == nil is enough, and a test for one certain error would be in the way.

## reminders_test.go:55
kind: problem
also: 56, reminders.go:56-60
cue: weak-test
Close waited exactly as long as it takes. 50 milliseconds are a guess. On a build server that has
much to do, the three letters are not out yet and the test is red for no reason, so it is
less stable than before. And when Close stops waiting for the last letter one day, no test
notices it.

A sleep in a test is right inside testing/synctest, where the clock waits for the goroutines.

## reminders_test.go:14
kind: fine
also: 9, 10, 11
cue: weak-test
A helper that ends the test looks harsh, and it is right here. Without a letter there is nothing
to compare. t.Helper makes the message point to the line that called write, and t.Fatalf says for which
member there was no letter. It would be a problem in a goroutine, because t.Fatal has to run in the
goroutine of the test.

## reminders_test.go:31
kind: fine
cue: weak-test
The same name and address stand in each row, and a constant could hold them. But a table is read one row
at a time, and each row says all that it needs.

## reminders_test.go:33
kind: extra
cue: weak-test
0.90 is what the letter has to say, so the row is not wrong. But it passes with the mistake in Letter
as well, because 90 has two digits of its own. A row with 5 cents would ask more: 0.05, and not 0.5.

## reminders_test.go:12
kind: style
l is a short name for a letter, and it looks like a 1. In a helper of six lines that is a matter of
taste, and a remark about it takes attention away from the three that matter.
