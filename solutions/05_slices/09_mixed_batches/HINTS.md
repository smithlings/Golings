Hints for this exercise, from far to near. Take one at a time.

## Do the checks and the preparation first

Return the error for a size below one before anything else, since Chunk
would panic. Then work on a copy of the ids, so the caller's order stays.

## Sort, drop repeats, split

Compact only removes repeats that are next to each other, so sort first.
Then slices.Chunk gives you the groups of at most size.

## Render each group

Turn every id in a group into text, join them with commas, and collect one
string per group. Return the collected lines and a nil error.
