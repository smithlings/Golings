# Key

## 1
verdict: broken
cue: shared-backing-array
The basket has room for ten items and holds two, so append does not need a
new array. Both calls write to the same third slot and the second gift
replaces the first: both customers get a pen.

What gave it away is an append to a slice that came in as a parameter. Nobody
can see in this function who else holds the same array. A test with only one
customer passes. In real code the two calls are rarely next to each other:
they sit in two handlers that share a default list.

## 2
verdict: fine
cue: captured-variable
Since Go 1.22 every iteration has its own port, so each function keeps the
port it was made with.

This was one of the best known bugs in Go for ten years, and much advice
online still tells you to write port := port first. The habit worth keeping
is to ask where the variable is declared. If var port int stood above the
loop and the loop assigned to it, all the functions would share it and
report the last port. A module whose go.mod says go 1.21 or older also still
has the old behaviour.

## 3
verdict: broken
cue: bytes-not-characters
len and title[:20] count bytes. A customer who types é, ß or an emoji can
have a character cut in half at byte 20, and the page shows a replacement
mark.

The cue is a number used on text that people typed. The same code on a hex
digest or an order number is fine, because every character there is one
byte. In real code the cut is often hidden in a database column limit or a
log helper, and the first report says that the export is corrupt.

## 4
verdict: fine
cue: shared-backing-array
The third index sets the capacity of the slice that append sees. It is full,
so append has to copy, and each customer gets a list of their own.

A plain append(basket, gift) would write both gifts to the same free slot, and
both customers would get the pen. A few characters decide everything.
slices.Clone before the append does the same job and says so more plainly.
If the full slice expression had been basket[:len(basket):cap(basket)], the
bug would be back.

## 5
verdict: broken
cue: number-edges
Integer division comes first and drops the fraction, so 3 / 4 is 0 and the
label says 0% until the last item is packed, when it jumps to 100%.

packed * 100 / total gives 75. The guard for zero is there, which makes the
function look careful, and it is right to be there. Tests with 0 of 4 and 4
of 4 both pass, so look for a test in the middle. With very large numbers
the multiplication could overflow instead, but a shop does not pack that
many mugs.

## 6
verdict: fine
cue: zero-or-absent
With no tags this returns nil. Appending to a nil slice, ranging over it and
taking its length all work, so these callers cannot tell the difference.

Two things could look wrong here. The slice is never made, which append
handles, and word[1:] cuts a string by bytes, which is safe because the line
above has just checked that the first byte is #. The answer flips when nil
can be told apart: encoding/json writes a nil slice as null and an empty one
as [], and that has broken many front ends.

## 7
verdict: depends
cue: shared-backing-array
The fact that flips it is whether the caller still needs its order.
slices.Sort sorts the caller's own array. If the slice was built just for
this call it is fine. If it holds prices in the order they were charged, and
the page draws them as a chart afterwards, the chart is now wrong.

The name Median promises an answer and says nothing about a change, so a
reader of the calling code has no reason to suspect it. That is why most
careful versions sort a clone, or say in the comment that the slice is
sorted in place, as the slices package does.

## 8
verdict: broken
cue: defer-in-loop
defer waits for the function to return, not for the iteration to end. After
about a thousand files the process has no file descriptors left and os.Open
fails with "too many open files".

Every line is what a careful person writes, which is why this gets through
review. With ten configuration files the same loop is fine. Moving the body
into its own function gives each file its own return, and here os.Stat would
need no open file at all. In a server the limit is shared, so the error
often appears in some other code that wanted to open a socket.

## 9
verdict: fine
cue: copied-value
The loop writes through the index, so it changes the array the caller holds,
which is what was asked for.

The version to be afraid of is for _, p := range prices { p -= p * percent /
100 }, which changes a copy and compiles without a word. In a function
that returns a result, a change to the argument would be a surprise. This one
returns nothing, so changing its argument is the only thing it can be for.
The division rounds each discount down by less than a cent, which is a
decision someone should have made on purpose.

## 10
verdict: broken
cue: discarded-error
For "2x" or "two" Atoi returns 0 and an error, and the error is thrown away.
The order is saved with a quantity of 0 and nobody is told.

The underscore is the cue. Ask what the caller sees when the call fails:
here, a number that looks real. Discarding the error would be fine if 0
meant "not given" and the page showed the field again. It gets worse with a
number that is too large: Atoi then returns the largest int together with
the error. And "-3" is a valid number, so it needs a check of its own.
