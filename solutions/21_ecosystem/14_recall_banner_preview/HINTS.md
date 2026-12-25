Hints for this exercise, from far to near. Take one at a time.

## Only some inputs break

Plain English text passes. Try the accented title and the Japanese one
and look at the bytes of what comes out, not at how it prints.

## The cut can land inside a character

The width counts characters, but the cut is made at a byte offset. A
character that takes several bytes can be split in the middle, leaving
bytes that are not valid text.

## Count characters, cut between them

Convert the text to a slice of runes, compare and cut by rune count, and
convert back. Leave the text alone when it already fits.
