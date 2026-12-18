The change needs the field as a value, and {b} already has one.

{b} makes each mistake a *FieldError with Field and Err, joined together.
Fields is a walk over the joined errors that picks the type out of each.
The messages are free to change, and a caller's wrapping does not matter.

{a} has only text. A field name is the start of a string made with "%w",
so Fields has to take the text apart again: split lines, cut at ": ". That
passes today, and it breaks the day a reason contains a colon, a field is
called something with a space, or the messages are translated. The honest
fix is the one {b} has: a type that carries the field. {a}'s version of
this change is to bring that type in, and rewrite every place Validate
creates a mistake.

{a} is the better start when only people read the errors. Say Validate
feeds a log line and a command that prints it: a wrapped sentinel with a
short prefix is all that is needed, and a type with an Unwrap method would
be code nobody reads.

Neither is wrong. A wrapped sentinel is enough as long as callers only ask
what kind of mistake it was. Once they ask where, the where must be data,
not text. Ask who will read the next error: a person or a program.
