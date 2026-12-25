# Key

## studio.go:10
kind: problem
also: studio.go:11, studio.go:9, studio.go:8, studio.go:7, studio.go:15, studio.go:16, studio.go:14, studio.go:13
cue: breaking-change
The line that is missing here did something. A blank import runs the init functions of a
package, and that of image/png tells image that there is such a format. Without it,
DecodeConfig answers "unknown format" to every PNG, so a customer with a screenshot is
turned away. It is the same trick as with a database driver.

The linter did not say that the import is useless. It asked for a comment that says why it is
there, like the one behind image/jpeg. The line is deleted, so it has no number in the new
file. The test only sends a JPEG.

## studio.go:33
kind: problem
also: studio.go:32, studio.go:31
cue: weak-test
The old condition says: not both. The new one says: neither of them. They agree when a pot has
both or nothing, and these are the two pots in the test. A pot that is paid and still at 200
degrees now goes to the customer, and so does a cool one that nobody has paid for.

When the brackets go, && has to become ||, as in !p.Paid || !p.Cool. The new line is easier to
read, as the linter promised, and it says something else. For a condition with two parts,
write down all four combinations before you believe that a rewrite is the same.

## studio.go:54
kind: problem
also: studio.go:49, studio.go:42, studio.go:44
cue: discarded-error
This warning was right. The comment on Store says that Close sends the last piece and knows
whether the file has arrived. If it has not, SaveNames returns nil and the names are gone.

The change does not cause this, it was so before. But until now a warning pointed at it, and
_ = tells the linter and the next reader that somebody has thought about it. That is worse
than the warning. SaveNames should return the error of Close when nothing went wrong
before it. A colleague who has no time for that should leave the warning in place.

## studio.go:72
kind: fine
cue: discarded-error
The same line as in SaveNames, and here it is right. LoadNames only reads. When Close
runs, all names have arrived and ReadAll has reported any error. If closing goes wrong
now, there is nothing left to lose, and an error would only take good names away from the
caller. So _ = says something true here: we have seen it, and it does not matter.

## studio.go:66
kind: fine
cue: error-identity
errors.Is says yes to everything that == says yes to, and also to an ErrNoFile that a
store has wrapped with the name of the file. The comment on Open promises ErrNoFile if there
is none, and that is just the case in which an empty list is right. Any other error is
still returned two lines later.
