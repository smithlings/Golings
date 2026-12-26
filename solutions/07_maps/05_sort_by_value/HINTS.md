Hints for this exercise, from far to near. Take one at a time.

## Start from the keys

TopN is a stub. A map has no order, so first get something that does:
the words as a slice.

## Sort with a comparison that looks values up

The sort function receives two words, and you compare their counts through
the map. Higher counts must come first, and equal counts fall back to
comparing the words.

## Then cut the list to n

Chain the two comparisons so the second only applies on a tie. Return
the first n words, but never slice past the end when there are fewer than n,
and return nothing when n is zero or negative.
