Hints for this exercise, from far to near. Take one at a time.

## What s[i] is

The loop in Offsets walks the string byte by byte. For a character that takes
more than one byte, no single byte equals the rune you are looking for.

## Let range decode

Ranging over a string yields the byte offset where each character starts,
and the character as a rune. Compare that rune with target, and keep the
offset as it is.

## The same offsets are the places where Cut may cut

Every offset that range gives you is a clean place to cut, and so is the end
of the string. You want the last one that is not above limit. Try it by hand
with "cafés" and a limit of 5, and check that the é is still there.
