# Key

## 1
verdict: fine
cue: copied-value
A value receiver gets a copy, and here the thing copied is a map. The copy refers
to the same data, so t[kind]++ is visible in the caller's tally.

If Tally were a struct with an int field, the same receiver would lose every
count, so look at what the type is made of before you judge the receiver. A
struct with a map field would work too, which is a common half-way case: the map
changes arrive and a total next to it does not. The report makes its map with
Tally{}. Declared as var tally Tally it would be nil, and the first Count would
panic.

## 2
verdict: broken
cue: shared-backing-array
p is a window on the buffer that io.Copy fills again for the next reading. The
recorder keeps the window and not the bytes, so in the evening the entries all
show the last reading, some of them cut short or with old digits at the end.

What gives it away is a slice that came in as a parameter and is stored for
later. The documentation of io.Writer says it in one line: Write must not keep
p. If each call came with a fresh slice this would work, and that is how many
tests call it, with []byte("120/80").

## 3
verdict: broken
cue: discarded-error
A Scanner accepts lines up to 64 KB by default. Thirty years of notes can be
longer. Then Scan returns false, just as it does at the end of the file, and the
function returns the names it has so far with a nil error. Everybody after that
patient is missing.

The nil in the last line is the cue: after a loop over Scan, it should be
scanner.Err(). A larger buffer would let the long line through, but a disk that
fails in the middle would still look like the end. With a strings.Reader and
short lines nothing can go wrong, which is why the tests are green. In real
imports somebody notices weeks later.

## 4
verdict: depends
cue: zero-or-absent
The fact that flips it is whether a third kind of visit exists that costs money.
The text gives two prices and does not say that these are all kinds there are.
If the clinic has only these two, or the others are free, 0 is right. If somebody
adds a HouseCall, it compiles, matches no case and lands on the bill as 0.00.

The compiler does not tell you that a type switch misses a type, so the last
return has to decide what an unknown visit means. Here 0 says both "free" and
"never heard of it". Returning an error for an unknown type keeps the two apart.
In a real program the new type is added in another package, by someone who has
never seen this function.

## 5
verdict: broken
cue: typed-nil
The nil that comes in has the type *Gateway. Stored in the Sender field it
becomes an interface with a type and no value, and such an interface is not equal
to nil. Remind goes on to Send, which reads the address through a nil pointer and
panics.

The check in Remind looks right, and it is. The mistake sits in the constructor,
where a concrete pointer turns into an interface. A program that always passes a
real gateway never notices, so this breaks first in tests and training rooms. An
if gateway == nil in the constructor helps, because there the variable is still
a plain pointer.

## 6
verdict: fine
cue: error-identity
Comparing with == is right when the function returns the value itself, and Decode
returns the bare io.EOF when the input ends after a complete value. A file that
is cut off inside an object gives io.ErrUnexpectedEOF, a different error, so it
reaches the second check and is reported.

errors.Is(err, io.EOF) works as well, and many teams write it everywhere so that nobody
has to think about it. Readers in Go return io.EOF itself, and their callers may count
on that. The bug to look for in such a loop is a check that treats a file which was cut
off like a good one.

## 7
verdict: broken
cue: copied-value
entry.(Appointment) takes the struct out of the interface, and what you get is a
copy. a.Start changes in the copy, the copy is gone at the end of the if, and the
calendar shows the old times. The patients come too early and nobody sees an
error.

It would work if the calendar held *Appointment values and the assertion asked
for that type, or if the loop stored the result with calendar[i] = a. Note that
the index alone is not enough: calendar[i].(Appointment).Start += minutes does
not compile. In real code a type switch with several cases hides the same copy.

## 8
verdict: fine
cue: shared-backing-array
A string never changes, so string(p) has to copy the bytes out of the buffer.
Each entry keeps its own weight whatever io.Copy does with the buffer later. For a
[]byte, bytes.Clone(p) would do the same.

In a review the conversion looks like a matter of taste. If someone "saves an
allocation" and stores p itself in a [][]byte, every entry becomes a window on
the one buffer and shows the last weight. The question to ask is always the same:
who owns this slice after the call? It also matters that one call holds one
weight. With a network connection in place of the scales, a weight could be split
over two calls.

## 9
verdict: fine
cue: typed-nil
The parameter is an interface already. NewReminders(nil) passes an interface with
no type and no value, the field is nil, and the check in Remind works.

With *Gateway as the type of the parameter, the same call would panic: the field
would hold a type with a nil pointer inside, and that is not equal to nil. The
danger is still there for a caller that writes var g *Gateway and passes g. The
text says that the test computer passes the word nil, so that does not happen
here. When you see a check for a nil interface, find the line where the pointer
became an interface.

## 10
verdict: depends
cue: error-identity
The fact that flips it is whether FirstFree returns ErrNoSlot itself or an error
that wraps it. Returned bare, it is equal and the patient gets the waiting list.
If the calendar adds the doctor's name with %w, the result is a new error, the if
never runs, and the patient sees an error message.

"Reports with ErrNoSlot" can mean either, and both are common. errors.Is(err,
ErrNoSlot) looks inside and is right in both cases, so a reviewer can ask for it
without knowing the answer. In real code the bare error usually came first. Then
someone added the name to make the log more useful, and every == in the callers
stopped matching without a word from the compiler.
