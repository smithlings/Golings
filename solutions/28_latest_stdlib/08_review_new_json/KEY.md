# Key

## nursery.go:20
kind: problem
also: nursery.go:25, nursery.go:24, nursery.go:23
cue: zero-or-absent
Most plants are not counted and have 0 here. v1 left the field out. v2 leaves out only what
would be empty text, an empty list, an empty object or null, and a 0 is none of these. The list
now says "left":0 for every ordinary plant, and a program that lets nobody order more than
what is left lets nobody order any.

The tag did not change, so the diff does not show this line as changed. Both plants in the
test have something left. In v2 the tag for it is omitzero, which leaves out the zero value
of any type and also works in v1. If the programs treated 0 as "not known", the change would
do no harm, but nobody here can see their code.

## nursery.go:31
kind: problem
also: nursery.go:30, nursery.go:35, nursery.go:36, nursery.go:28, nursery.go:29
cue: map-order
v1 wrote the entries of a map sorted by name, so the same prices gave the same text and the
same hash. v2 takes them in the order in which Go walks through the map, and that is another
one each time. Version returns a new value although no price has changed. Forty programs ask
every minute, and nearly each time they fetch the whole list with all photos. The list in
`go doc encoding/json` says so, about half way down.

Nothing breaks, and nobody sees a wrong price. The bill for the traffic would tell, or a slow
server. A map with one entry, as in the new test, has only one order. The option
json.Deterministic(true) for Marshal brings the fixed order back. Where nobody compares the
text, the order does not matter.

## nursery.go:43
kind: problem
also: nursery.go:49, nursery.go:55, nursery.go:56, nursery.go:47, nursery.go:39, nursery.go:40, nursery.go:41
cue: breaking-change
v1 matched "Count" with the tag count. v2 does not. A name that no field has is skipped
without an error, so Count stays 0, and two lines later 0 becomes 1. Somebody orders 40 pots
of ivy, gets a confirmation, and one pot arrives.

Two small kindnesses meet here: skipping what is not known, and taking 1 for a missing count.
Each is fine alone. The comment on Order says that two programs do this. The tag option
case:ignore, or json.MatchCaseInsensitiveNames(true) for Unmarshal, lets the old spelling in.
If all programs were your own, you could correct them instead. RejectUnknownMembers would
at least turn the wrong order into an error, but the two garden centres still could not
order.

## nursery.go:19
kind: fine
cue: zero-or-absent
The loop that turned a nil slice into an empty one is gone, and "pots":[] is still in the
list, because v2 does this by itself. The new test has a plant without pots and shows it.
Even null would be read the same, as the comment says. Of all changes in this diff this is
the one you see most, and it is right.

## nursery.go:17
kind: fine
cue: zero-or-absent
This tag says omitempty as well, but the field is text. Empty text is empty for v1 and for v2,
so a plant without a Latin name has no "latin" in either list. The rule changed for numbers
and bools, not for text and slices. Look at the type of the field before you worry about
the tag.

## nursery_test.go:16
kind: extra
also: nursery_test.go:17, nursery_test.go:18, nursery_test.go:19, nursery_test.go:20
cue: weak-test
A fair remark. A map with one plant has only one order, so this test is green however the
map is written. With ten plants and a few runs it would have turned red. The test looks as if
it covered just what this change breaks, which makes people trust it.

## nursery_test.go:25
kind: extra
also: nursery_test.go:27
cue: weak-test
A fair remark. The orders in this test are written as we would write them. The two programs
that spell it "Count" are only in a comment. An order that really came from one of them,
copied into the test, would have shown the difference at once.
