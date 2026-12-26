Hints for this exercise, from far to near. Take one at a time.

## Read the compile error first

It names the line in Sell that assigns into the map. stock[line.SKU] is a
value that the map may move around, so Go refuses to let you change one of
its fields. You already hold a copy of the item in a variable.

## Then follow an order whose last line is bad

Change the copy and store it back under the same key, and the code compiles.
Now walk through an order of two lines where the second one fails. The first
line has already been stored by then.

## Decide first, change the map afterwards

Either check the whole order before the first change, or work on a copy of
the map (maps.Clone) and copy it back at the end (maps.Copy). If you check
first, remember that two lines can name the same SKU. Assigning a new map to
the parameter does not reach the caller.
