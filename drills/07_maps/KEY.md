# Key

## 1
verdict: fine
cue: nil-map-write
For the first owner in a row, rows[p.Row] finds nothing and gives a nil slice. append is
made for that: it creates an array and returns a slice, and the assignment stores it.
The outer map exists, because the literal with the empty braces has made it.

You may miss an `if _, ok := rows[p.Row]` before the append. It is not needed, and most
Go code leaves it out. In real code this line is the usual way to group things.

## 2
verdict: broken
cue: nil-map-write
`var total map[string]int` declares a map and does not make one. It is nil. The first
basket writes to it, and the program stops with "assignment to entry in nil map".

The type is right and the loop is right, so the eye goes past the first line. Write
`total := map[string]int{}` or use make. A test with an empty list of baskets passes,
because then nothing is written. In real code the variable often stands at the top of a
long function, far from the first write, and the compiler does not warn you.

## 3
verdict: fine
cue: handed-out-state
Look at the way in and the way out. On the way in, the slice comes from strings.Split,
which has just made it. Nobody else holds it, so ParseTeam can keep it without a copy.
On the way out, First clones the part that it returns, and callers sort their own copy.

A constructor that keeps a slice is a reason to stop. Then ask where the slice comes
from. A copy here would do no harm and bring nothing. In real code you find many clones
that nobody needs, and a few missing ones that matter.

## 4
verdict: depends
cue: nil-map-write
The open fact: does OpenShed always make the map, also for a shed that has never lent a
key? If it does, Lend is right. If it leaves the field out when there is nothing to
read, Borrowed is nil, and the first key that is lent stops the program.

Both are common. A test with a shed that is in use would not show the difference, so ask
for a new one. You can also make Lend independent of the answer: if s.Borrowed is nil,
make it there. That costs three lines, and then Shed{} works too. In real code that is
worth it for a type that is built in more than one place.

## 5
verdict: broken
cue: captured-variable
There is one variable votes, and all the functions count in it. After two votes for the
first song, the first vote for the second song returns 3.

A closure that keeps a counter is a good idea, and with one song this would work, so a
small test passes. The line `votes := 0` runs once here. Inside the loop it would run
for each song, and each function would have its own counter. In real code the same
mistake gives all customers one limit, or all pages one cache. Test such a function with
two of them, and use them in turn.

## 6
verdict: fine
cue: nil-map-write
For most gardens tools is a nil map, and both methods handle that. Reading from a nil
map gives the zero value, here false, and delete does nothing if the key is not there or
if there is no map at all.

delete looks like a write, and that is why this looks dangerous. A check for nil in
front of it would do no harm and bring nothing. In real code you meet such checks often,
and you can leave them out.

## 7
verdict: broken
cue: copied-value
Offer has a value receiver, so s is a copy of the Swap. The new map is stored in the
copy, the bags are written into it, and when the method returns, both are gone. Bags
says 0 afterwards. There is no panic and no error.

The check for nil looks like proof that somebody has thought of the empty value. It
prevents the panic, and it hides the real mistake. With `(s *Swap)` on both methods it
works. It is easy to miss in a test that starts with a Swap whose map is already made,
because the copy then points to the same map. In real code, making a map inside a method
always needs a pointer receiver.
