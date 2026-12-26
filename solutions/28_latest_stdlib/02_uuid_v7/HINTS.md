Hints for this exercise, from far to near. Take one at a time.

## Look at what the IDs need to be

The first test wants IDs that sort in creation order, in the 36-character
dashed form. Random bytes written as hex do neither.

## Go 1.27 has a uuid package, and v7 starts with a timestamp

`go doc uuid` lists the constructors and Parse. A version 7 UUID has the time
in front, so later IDs compare greater. String gives the dashed form.

## Generate with the package, validate by parsing

Return the string of a new version 7 UUID. For validation, parse the string
and accept it only if parsing worked and the version nibble, the high four
bits of byte 6, is 7. The length check can go. To turn away the other ways to
write a UUID, compare the string with the form the package itself writes.
