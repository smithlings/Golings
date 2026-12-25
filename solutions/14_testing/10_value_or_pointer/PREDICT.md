# Predict

Read track.go, and answer before you run anything. A wrong guess is fine. Comparing it with
what happens is the lesson.

## Read gets 1,000 lines. About how many allocations does it make, and where?

About 1,000 in parse, one for each point, and about ten more while append makes the list
longer. Each point is still needed after parse has returned, so it cannot stay on the
stack of parse.

A []Point holds the points themselves, one behind the other. If you know the length, that is
one allocation, for 100 points or for 100,000. The list of pointers also needs 8 bytes more
for each point, and the garbage collector has to follow each of them.

Measured for 10,000 lines, on an Intel i5-6300U with Go 1.27.5:

| Read | allocations | memory | time |
|---|---|---|---|
| list of pointers | 10,019 | 470 kB | 2.3 ms |
| list of values, made with its full length | 2 | 164 kB | 0.9 ms |

## Length calls delta for each of 999 steps, and delta returns a pointer to a new Point. How many allocations does Length make?

None. delta is so small that the compiler puts its code into Length. There it sees that nobody
needs the point after the next line, and leaves it on the stack.

So "a pointer means an allocation" is as wrong as "a pointer is faster". It depends on
whether the value outlives the call. In the solution delta returns a value all the same,
because that says what is meant. It does not make Length any faster.

## A colleague wants to remove every * from this file. Which one has to stay, and why?

The one in func (t *Track) Add. Add changes the track. With a plain Track it would change a
copy, and the caller would never see the new point (06_structs/03).

That is the order in which to decide. First the meaning: does a method change the value, does
it hold a lock, must two places share it? Then it is a pointer. If not, use a value for small
structs like this one. Measure only where a program is too slow.

Len and Length change nothing, and could have a plain Track. Many teams keep the pointer there
too: when one method of a type needs it, all get it, so that they match.

## Ready? Write yes below once your answers are final.
yes
