Hints for this exercise, from far to near. Take one at a time.

## Where does the slice start?

When no tag is added, whatever the slice was at the start is what gets
returned. Look at how it is declared.

## A nil slice encodes as null

A slice declared with only a type is nil, and encoding/json writes nil as
null. Appending later makes it non-nil, but with no tags nothing is
appended.

## Start from an empty slice

Change the declaration so the slice begins as an empty, non-nil slice.
Nothing else in the function has to change.
