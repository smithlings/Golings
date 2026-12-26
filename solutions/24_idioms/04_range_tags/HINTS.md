Hints for this exercise, from far to near. Take one at a time.

## Run the table, then read both loops and the helper

One of the cases fails, so something is off by one. The check also dislikes
loops that count an index by hand.

## The slices package has the common jobs

Look at go doc slices for sorting and for removing duplicates. For the first
loop, range over the tags instead of indexing them.

## Normalize, then sort, then compact

Range over the input, clean each tag, and keep the non-empty ones.
Afterwards sort the result and drop neighbouring duplicates with the slices
functions, so the contains helper is no longer needed.
