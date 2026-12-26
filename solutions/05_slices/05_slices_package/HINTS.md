Hints for this exercise, from far to near. Take one at a time.

## One function per job

Each of the three functions maps onto a function from the slices package
listed in the header. Start with Has, which is a single call.

## Find the position first

AddAfter and Remove both need to know where a song is. Index returns -1
when it is not there, so check for that before using the position.

## Edit and assign

For AddAfter, insert at the position just past the anchor, or append when
the anchor is missing. For Remove, delete the one element at the position.
Always return the slice the function gives you.
