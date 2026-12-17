Hints for this exercise, from far to near. Take one at a time.

## What s[i] is

The loop walks the string byte by byte. For a character that takes more
than one byte, no single byte equals the rune you are looking for.

## Let range decode

Ranging over a string yields the byte offset where each character starts,
and the character as a rune. The offset is exactly what Offsets has to
return.

## Compare runes

Replace the index loop with a range loop over s, and compare the rune it
gives you with target. Append the offset, not a count of characters.
