# Key

## meters.go:42
kind: problem
also: 37, 38, 44
cue: defer-in-loop
A deferred call waits for the end of the function, not of the turn. readHouse was a
function of its own, so each file was closed before the next one was opened. Now all of
them stay open until Report returns. Every system limits how many files a program may
have open. Go raises its own limit as far as the system allows, and that may be a thousand
files on one computer and half a million on another. With 4,000 houses the report works
for you, and on a server with a low limit Open fails and there is no report at all.

The line is the same as before and only its place has changed, which a diff does not make
obvious. The test has two files. A small function that opens, reads and closes one file
puts it right. In a folder with ten files nobody would ever notice.

## meters.go:77
kind: problem
also: 78
cue: number-edges
Turned round, "at most maxLitres" becomes "more than maxLitres". Here it became "at least",
so 9999 is now refused. The comment on maxLitres says that this value does arrive. One
burst pipe is enough: Report stops at the first bad line, and the whole town gets no
report that night.

The first half of the condition shows how it goes: >= 0 became < 0. If the meter could
never show 9999 in practice, the new line would do no harm, but it would still not be
"no change". Whenever a condition is turned round, put the limit itself into both.

## meters.go:60
kind: problem
also: 45, 46, 53, 54, 57, 58, 59, 71, 75, 78
cue: breaking-change
The old error said "mill-lane-2.txt: line 212: ...". The new one names the file and leaves
out the line, because the count n went away together with the old loop. The comment on
Report still promises the number, and the office uses it to correct the file by hand. Now
somebody has to look through a year of lines.

readMonths is the only one that can know the number, so it has to count and add it here.
An error that nobody but a program reads could do without. In real changes the text of
an error is the first thing to get lost, because no compiler and hardly any test looks
at it.

## meters_test.go:26
kind: extra
also: 25, 30, 31
cue: weak-test
A fair remark. 12000 is refused by the old code and by the new code. With 9999, which has
to be taken, and 10000, which has to be refused, the changed limit would have shown. The
condition below it asks for the name of the file and not for the line, so it does not
notice that the number is gone. Run on the old code first, a stricter test would have
been the proof for "no change in behaviour".

## meters.go:62
kind: fine
cue: zero-or-absent
The if and its else became one line, and nobody asks any more whether the month is there
already. It is not needed. Reading a key that is missing gives 0, and 0 plus the litres is
what the old else branch stored. The map was made a few lines above, so writing is safe too. It would
matter if the program had to tell a month without water from a month without lines, and
both versions treat these the same.

## meters.go:70
kind: fine
cue: number-edges
The && has become || and the == has become !=, which looks like two changes. It is one. The
old condition said when a line is good, and this one says when it is bad. A line is good
if both parts are true, so it is bad as soon as one of them is not. With && here, a line
without a space would go on if its length happened to fit.

## meters.go:64
kind: fine
cue: discarded-error
This can return a map that is half full, together with an error. That looks careless, but
Report checks the error first and then drops the map, as Go callers do. The error of the
Scanner is not lost either: Report puts the name of the file in front, just as before. If
a caller used the map in spite of the error, it would show too few litres.
