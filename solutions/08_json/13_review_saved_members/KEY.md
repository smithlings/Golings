# Key

## members.go:16-18
kind: problem
also: 24
cue: breaking-change
The file holds numbers. Yesterday 1 was a member and 2 a trainer. Now 1 is a junior and 2
a member, and nobody has changed the file. On the first morning every member pays 400
cents instead of 600, and every trainer has to pay. The next Save writes the same numbers
again, next to those of the people who joined today, and then nobody can tell the old ones
from the new ones.

With iota, a line in the middle moves all the lines below it. For numbers that live only
inside the program that is fine, because it is compiled as a whole. Once they are in a
file, a database or a message, new values go at the end. Still better is a word in the
file, "member", which does not depend on any order.

## members.go:55-56
kind: problem
cue: discarded-error
This is right for the one error it was made for, a file that is not there. ReadFile has
others: no rights to read, a disk with errors, too many open files. Each of them now looks
like a new hall with nobody in it. The desk adds the first visitor, calls Save, and the
file with 900 people is replaced by a file with one.

Before the change, Load returned the error and the desk did not start. That is what should
still happen for all the others: if errors.Is(err, fs.ErrNotExist), return nil, nil, and
otherwise return the error. Chapter 10 is about this.

## members.go:45-46
kind: problem
also: 44
cue: number-edges
In 18 years there are four or five days more than 18 times 365. So everybody becomes a
member four or five days before the birthday, and somebody who joins in that week pays 600
cents instead of 400. The comment above promises the birthday itself.

No number of days is right for every year. The calendar knows: day.Before(born.AddDate(18,
0, 0)). For a rough number, such as the average age of all members, dividing by 365 is
good enough.

## members.go:25
kind: fine
cue: zero-or-absent
The people in the old file have no birthday, and after Load their Born is the zero time.
That is no damage: nothing reads Born after somebody has joined, and omitzero keeps the
empty date out of the file. A new field that old files do not have is the friendly kind of
change. It would be a problem if somebody worked out the age of all people from it.

## members_test.go:30
kind: fine
cue: weak-test
A fixed date in a test looks as if it goes stale, and it would if LevelFor asked time.Now.
But the day is an argument, so the 13 years stay 13 years. That argument is the good part
of LevelFor: any day can be tested, also the one before a birthday. This test just does
not do it.

## members_test.go:12
kind: extra
also: 16
cue: weak-test
The test writes a file with the new numbers and reads it with the new numbers, so it is
green whatever they are. A file as last year's program wrote it, kept as text in the test,
would have been red at once: [{"name":"Ada","level":1}].

## members.go:35-36
kind: style
The cases stand in another order than the levels. A switch over constants does not care,
and neither should a review.
