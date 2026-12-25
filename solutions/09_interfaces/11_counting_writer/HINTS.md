Hints for this exercise, from far to near. Take one at a time.

## Replace one method and keep the other

Download has two methods already, Write and Close, both from the embedded value. You
only want to change Write. Your Write still has to reach the connection: the field is
called WriteCloser. bytes.ReplaceAll returns a changed copy of a []byte.

## Two numbers, two readers

Sent is for the website and counts what arrived. The number that Write returns is for
the caller. Look up with `go doc io.Writer` what it counts, and between
which limits it must lie. Then think of a text with one line end: how many bytes did
the caller give you, and how many did you send?

## When something goes wrong

Sent still has to grow by what did arrive before the error. For the caller, the count
only has to be less than the length of p: 0 is honest when you cannot tell how much of p
went out. If you write in several steps, stop at the first one that fails.
