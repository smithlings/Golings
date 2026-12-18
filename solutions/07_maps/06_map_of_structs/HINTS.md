Hints for this exercise, from far to near. Take one at a time.

## Read the compile error

It names the line in Sell that assigns into the map. Look at what is on
the left of that assignment.

## Map entries cannot be changed in place

stock[sku] is a value that the map may move around, so Go refuses to let
you assign to one of its fields. You already hold a copy of the item in
the variable from the lookup.

## Change the copy, then store it back

(Storing pointers, map[string]*Item, also works, but costs nil checks and
shared mutation. For small structs prefer the copy.)

Lower Qty on the local item, then assign that item to the map under the
same key.
