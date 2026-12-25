The question is whether all places are known before the first guest comes.

In the room they are. {b} makes them all at once, and then the plan looks like the room:
a row is a slice, and the picture is two loops over what is there. A place that does not
exist is outside the slice, so {b} has to look before it reads.

On the field they are not known. {b} cannot make a place for every point, and a negative
number is no index. So it gets a second way to keep guests, and every method first has to
ask which of the two it is. {a} keeps only what is taken. It needed one new condition in
exists, because a map with a struct as its key does not care how far apart two places are.

{b} is the better start when the change is about neighbours in the room. Say the theatre
wants to sell four seats side by side: {b} has each row as a slice and can look at a part
of it, row[i:i+4]. {a} has to build that row first, or ask the map for every single seat.

The shipped code was a third way: one number made of two. It is not wrong as such, but it
works only while the factor is at least as large as the number of seats, and no
compiler checks that. A struct as the key says the same thing and has no such limit.
