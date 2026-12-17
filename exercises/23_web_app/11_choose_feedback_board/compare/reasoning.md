The change gives every handler the same new dependency, and one of them
needs the clock it did not need before.

{b} keeps what the handlers share in one struct. The logger is one new
field, set once in NewApp. The list handler already reaches the clock
through the receiver, so "5 min ago" is one line, and the new count
handler is a method with nothing to wire: it finds the store and the
logger on its receiver.

{a} gives each handler exactly the arguments it uses, which was a fair way
to write it while there were two handlers and at most two dependencies.
Now the logger goes into three signatures, the list function gains the
clock, and every call in NewApp changes with them. A fourth dependency,
say a rate limiter, touches every line again, and a handler that forgets
to take the logger simply does not log.

{a} is the better design when the handlers do not share their dependencies.
Say the count endpoint moves to its own package for an internal tool that
has a store but no clock and no logger. A function that takes only a store
can be built there as it is, while {b}'s method drags the whole struct
along.

Neither is wrong. A struct pays off once several handlers need the same
things. Ask how many handlers will share the next dependency.
