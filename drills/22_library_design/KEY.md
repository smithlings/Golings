# Key

## 1
verdict: fine
cue: breaking-change
The names of parameters and results are not part of the type of a function. Callers pass
values by position, and no call can mention p or port.

In a language with named arguments this would break callers, and a signature that
changes in a published package is always worth a second look. Two parameters of the same
type that change places would be the bad kind: it compiles, and the values are mixed up.
In real code good names help, because they are what people see in the documentation.

## 2
verdict: broken
cue: breaking-change
One star has been added, and every app still compiles. The method now belongs to *Tide
only. fmt gets a Tide, finds no String method on it, and prints {6 5 3.2} where it said
06:05 3.2 m before.

Calling tide.String() directly still works, because Go takes the address of a variable
by itself. An interface cannot do that, and fmt works through one. So the author's own
test may stay green. The receiver is part of what a package promises: it decides which
types fit which interfaces. An app that passes a Tide as a fmt.Stringer would at least
get a compiler error. In real code, saving the copy of three numbers is not worth any of
this.

## 3
verdict: depends
cue: query-per-item
The open fact: how many ids do the callers send? For a person with 12 bags in the basket
it is 60 ms, and nobody will notice. For a garden centre that orders 2,000 kinds at once
it is ten seconds.

You could calculate the limit from what is given: half a second is enough for 100
queries. That is a better answer than "queries in a loop are bad", and it gives you a
clear question for the people who call it. If nobody knows, one query with all the ids
removes the question. In real code such a function is written for the basket, and a year
later somebody finds it and uses it for a report.

## 4
verdict: depends
cue: error-identity
The open fact: how do the two programs recognise the error? With errors.Is they notice
nothing, because %w keeps ErrNoPort inside the new error. With `err == tides.ErrNoPort`
the comparison is false from now on. Everything still compiles, and the unknown port is
treated like any other failure.

The change is a good one, since the message now names the port. There are only two
programs, so look at them or ask. A package that the whole world uses cannot do that. It
has to expect that somebody compares with ==, unless the documentation has said from the
beginning that the error may be wrapped. In real code that sentence is worth writing on
the first day.

## 5
verdict: broken
cue: breaking-change
Each call `tides.Heights("Hull")` still compiles and does the same as before. That is
why adding a variadic parameter is often called safe. The type of the function has
changed, though, and the field expects the old type. For those apps the update ends with
a compiler error.

Leave Heights as it is and add a second function, such as HeightsFor(port string, days
int). It also has a clearer signature: with `days ...int` a caller can pass three
numbers, and two of them are ignored without a word. In real code, options are a good
use for a variadic parameter, if it is there from the first version. Adding it later is
a change for everybody who passes the function on.

## 6
verdict: fine
cue: breaking-change
Whoever reads tide.Time and tide.Metres by name does not see the new field, wherever it
stands. The two old fields keep their names and their types.

The new field is in the middle, and that would matter to code that builds a Tide without
field names, as in Tide{t, 3.2}. Such code stops compiling with any new field, also with
one at the end. The apps here never build one, and the documentation has said so. The
standard library adds fields to its structs in the same way and asks people to write the
names. In real code, ask who creates values of a type. If only the package does, adding
a field is one of the safest changes there is.

## 7
verdict: broken
cue: breaking-change
iota counts the lines. High was 1 and is now 2, and 1 means Middle. Every high tide that
an app has stored turns into a middle one after the update. Nothing fails, and the
numbers look sensible.

In the source code the order looks nicer, and a program that only uses the names would
never notice. As soon as a number leaves the program, into a database, a file or a
message, it is part of the promise. Add new values at the end. Better still, write the
numbers out for constants that are stored, such as `High Kind = 1`, so that nobody can
move them by accident. In real code a comment above the block, "stored, do not change",
helps as well.
