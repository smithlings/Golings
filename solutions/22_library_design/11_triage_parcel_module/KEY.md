# Key

## 1
verdict: fine
cue: breaking-change
Adding a method to an exported interface breaks everybody who implements it. Here
nobody outside can: isEvent starts with a lower-case letter, so only types in this
package have it. A shop calls the methods of an Event, and those are all still there.

A shop can embed an Event in a struct of its own, and that struct gets Place along with
the rest. Only a struct that embeds an Event and another type with a Place method could
stop compiling. That is rare, and Go modules accept it. Look for a method like isEvent
before you say that an interface cannot grow. In real packages it is often there for
exactly this reason, and a comment seldom says so.

## 2
verdict: broken
cue: breaking-change
The Go code of the shops still compiles. The files are the problem. One that was written
last week says "weight", the new struct looks for "weight_grams", and json.Unmarshal
ignores names it does not know. The weight is 0 and there is no error.

A JSON name is as much a promise as a function name, and no compiler checks it. If the
quotes never left the memory of one program, the change would be fine. To rename it, a
package has to read both names for as long as old files exist. In real life the first
sign is a bill for a parcel of 0 grams.

## 3
verdict: broken
cue: breaking-change
A shop that writes parcel.Client{Key: key} leaves Timeout at 0. In 1.4.0 that program
waited as long as the carrier needed. Now 0 means ten seconds, and booking a pallet,
which can take a minute, fails.

A limit is a good idea, and new programs should have one. The trouble is that old
programs get it without asking. If no call ever took ten seconds, nobody would notice.
In real libraries a changed default is the break that is missed most often, because
every program still compiles.

## 4
verdict: depends
cue: repeated-effect
The fact that flips it is whether the carrier answers a second order with the same
reference as it answered the first, without booking again. If it does, a repeated order
changes nothing, and shops only see fewer errors. If it does not, a busy carrier that
has accepted the first order books the parcel up to three times, and in 1.4.0 it was
once.

A timeout does not say that nothing happened. It says that you do not know. So before
anything is sent twice, look at the other side: what does it do with a copy? In real
code the documentation of the carrier has a paragraph on idempotency, or you have to
ask.

## 5
verdict: fine
cue: map-order
The result has the same names as before. Only their order is new, and the documentation
says that nobody may count on that. A shop that works with any order also works with
this one.

You can always promise more than you did. The way back is the dangerous one: from
sorted to random, once shops have got used to a tidy menu, even if the documentation
never mentioned it. After this release it is hard to take the sorting out again, and
that is worth a thought before you merge it. In real packages the same question comes
up with the order of errors, of log lines and of JSON fields.

## 6
verdict: broken
cue: breaking-change
The shop's type for the driver has Name and Price and no MaxGrams. It does not satisfy
Carrier any more, and the call of Register does not compile after the upgrade.

That all three carriers in the package have the method makes the change look complete,
and its own tests are green. Ask who else implements the interface. If Carrier had an
unexported method, no shop could have written one, and it could grow. The usual way out
is a second, small interface with MaxGrams alone. Register then checks with a type
assertion whether a carrier has it. The standard library does this too. For example,
http.Flusher has one method, and only some response writers have it.

## 7
verdict: fine
cue: zero-or-absent
A shop that does not know the new field leaves it at 0. The loop then does not run, and
Where asks once and returns the result, as it did in 1.4.0.

A new field in an exported struct is safe when its zero value means "as before", and the
comment says so. A timeout where zero means no limit would be safe for the same reason.
Two things could flip it. A default of three retries for 0 would change old programs,
and a shop that writes parcel.Tracker{key} without the field name would stop compiling.
The text says that shops write the name. Asking for a place twice is harmless, and
ordering twice would not be.

## 8
verdict: broken
cue: breaking-change
The tag keeps the old name, so the files are safe. The Go name is a promise too, and
that one has changed. Every shop that writes parcel.Parcel{Weight: 500} gets "unknown
field Weight" after the upgrade.

The care that went into the tag makes the change look finished. An exported field has
two sets of users: the code that names it and the data that carries its tag. A rename
has to keep both, and for a struct field Go has no way to offer an old and a new name
for the same value. A comment that says "Weight is in grams" costs nothing. In real
modules such a wish waits for v2, together with a few others.

## 9
verdict: depends
cue: error-identity
The fact that flips it is how the shops compare. errors.Is(err, parcel.ErrNotFound)
looks inside the wrapped error and still matches. err == parcel.ErrNotFound was true
in 1.4.0 and is false now, so the customer sees an ordinary error page.

The bare error was returned for a whole release, and == worked with it. If the
documentation had asked for errors.Is from the first day, you could release this with a
good conscience. A package that wants to stay free to add context wraps its errors from
the start, so that == never works and nobody gets used to it. In real reviews this
passes as "only a better message".

## 10
verdict: broken
cue: typed-nil
For a good label Check returns a nil of type *DigitError. The shops store it in a
variable of type error, which then holds a type and a nil pointer, and such an error
is not equal to nil. Every good label is refused.

All shops that write err = parcel.Check(label) still compile, which makes this worse
than an error from the compiler. With err := the variable would have the pointer type,
and the comparison would work. Functions that can fail return error, also when only
one type is possible, and errors.As gives callers the details. In real code the change
looks like a service to the callers, and the tests of the package use := and pass.
