Hints for this exercise, from far to near. Take one at a time.

## Start with Add and the failing test

Both Add and Remove are stubs that do nothing. Get Add working first,
then Remove, then Items.

## Find the SKU before deciding what to do

Add and Remove both need to know whether the SKU is already in the slice,
and where. A helper that returns the index, or -1, saves repeating
the search. slices.IndexFunc finds an element by predicate.

## Each method has a few steps

Add checks qty, then grows an existing item or appends a new one. Remove
errors when the SKU is missing or short, subtracts, and deletes the item
when it reaches 0. Items returns a sorted clone, never the slice itself.
