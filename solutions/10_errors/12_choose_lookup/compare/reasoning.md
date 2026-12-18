The change is two more answers to the same question, and the version with
fewer parts has fewer places to add them.

In {a} each answer is a variable and one line in Find. The two new ones are
two variables and two checks, and the existing code is not touched. The
message and the errors.Is match come from the same %w, so they cannot drift
apart.

{b} spreads one answer over four places: the exported error, the Kind
constant, a case in Error, and a case in Is. Two new answers are eight
edits, and a forgotten case in Is compiles and fails only when a caller
asks. The type was written for a caller that wants the service name from
the error. Nobody in this package does, because the message already
carries it.

{b} is the better start when callers need the data. Say the gateway has to
log the name and the kind for every refused request, or retry only when the
reason is a switched-off service for a minute: errors.AsType gives the name
and the kind as values, where {a} would give a string.

Neither is wrong. A sentinel says what happened, a type says what happened
and to what. Ask whether anyone will read the second part.
