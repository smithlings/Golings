# Key

## track.go:23
kind: problem
also: 17, 18, 60, 62, 64, 70, 71, 77, 78, 79
cue: untrusted-input
The description says that ReadWith stops with ErrTooLong. The option and the error
are there, with a comment each. No line reads MaxPoints and no line returns the error.
A website sets a limit of 100,000, feels safe, and a stranger's file with fifty million
points is read to the end.

That is worse than having no option, because now somebody relies on it. What is missing
has no line in a diff, so you find it only by taking each sentence of the description
and looking for the code that makes it true. A check in the loop, before the append, is
enough. In real life the author often wrote the description first and then forgot.

## track.go:89
kind: problem
also: 38, 39, 87, 88
cue: handed-out-state
Pauses returns the slice that the track uses itself. A website that sorts the pauses to
show the longest one first changes the order for all others. If a caller clears the
slice, Duration changes too, because it adds up the same pauses. The comment on Track
says that a track never changes and may be shared by goroutines, and with this method
that is no longer true.

Points, right above it, returns slices.Clone and says that the slice belongs to the
caller. This is a public package, so you cannot ask the callers to be careful. If
nothing outside this file could call the method, returning the slice would be fine.

## track.go:97-101
kind: problem
also: 56, 92, 93
cue: breaking-change
Programs that follow the documentation still compile. The old comment promised the time "with every rest on the way" and named clubs that use it for
the results of a race. A walk of 33 minutes with 30 minutes of rest was 33 minutes in
1.6.0 and is 3 now. The club gets a new winner and no error.

The promise of an exported function is what it returns, not only its signature. The
walking time is a good new feature under a new name, such as Moving, while Duration
stays as it was. If the old comment had left out the rests by mistake and the code had
always done so, a better comment would be all right in 1.7.0.

## track_test.go:29-41
kind: extra
cue: weak-test
A fair remark, and it points at the missing MaxPoints check. The test sets MaxPoints to
100 and reads four points, so it passes whether there is a limit or not. A second
reading with a limit of 3 that expects ErrTooLong would have failed. If you found this
line first, look in track.go for the line that should have made such a test pass.

## track.go:73-74
kind: extra
cue: breaking-change
A fair remark. Some recorders save one point every five minutes to spare the battery.
Then every gap is as long as PauseAfter, and every gap counts as a pause, also while
somebody walks four hundred metres. Read has no option to turn that off, so Duration is
0 for such a walk after the upgrade. A pause could also ask whether the metres have
hardly changed.

## track.go:50
kind: fine
cue: breaking-change
A new field in an exported struct can break a program that writes Stats{3, 170} without
names. The comment on Stats has told callers from the start to use the names, and with
those the new field is 0. Stats can still be compared with ==, since the field is
an int. A slice in its place would have ended that.

## track.go:61
kind: fine
cue: copied-value
This writes to a parameter, which looks as if it changed the caller's options. o is an
Options and not a pointer, so the function has a copy of its own. cmp.Or returns the
first value that is not zero, and the comment on PauseAfter promises exactly that: 0
means five minutes.

## track.go:109
kind: style
The line is long, and it asks for the last point a second time. A variable last would
read better here and in Duration. It works, though, and a remark about it would only
stand in the way of the three that matter.
