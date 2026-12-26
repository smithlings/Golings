Hints for this exercise, from far to near. Take one at a time.

## Look at what the loop in Report ranges over

Run the test a few times and compare the failures. Check what decides
the order of the lines.

## Map order is not defined

Go deliberately varies the iteration order of a map between runs. Ranging
over the map directly can never give a stable output.

## Sort the keys, then range over them

Collect the keys into a sorted slice, loop over that, and look each value
up in the map. maps.Keys gives an iterator over the keys and slices.Sorted
collects it into a sorted slice, so one expression builds it.
