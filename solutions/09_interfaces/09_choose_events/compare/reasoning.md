The change adds things to do with events, not new events. That is the
direction where {a} is cheap.

{a} gets two new functions, each a switch over the three kinds. Everything
about a rule is in one place: a reader sees the purchase limit and the
refund limit side by side, and the events themselves are not touched.

{b} keeps each kind as a type that knows its own behaviour, so every new
operation must go into the interface and into every type: two operations
and three types are six methods, plus the two exported functions that call
them. The rules for review end up in three files' worth of places, and
nobody sees both limits at once. The types were built so that a new kind of
event would be cheap, and this change is not that.

{b} is the better start when the next change is a new kind of event. Say a
chargeback arrives: in {b} it is one new type, and the compiler lists
every method it must have. In {a} it is a new constant and a case in every
switch, and a switch that misses the case still compiles, so Ledger quietly
returns 0 for a chargeback.

Neither is wrong. A switch makes it cheap to add an operation and costly to
add a kind; an interface does the opposite. Ask which of the two the next
change is likely to add.
