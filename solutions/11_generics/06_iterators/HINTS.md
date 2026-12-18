Hints for this exercise, from far to near. Take one at a time.

## Two things are missing from the result

Run the test and compare: the empty entries are still there, and the
order and duplicates are not handled. Decide how to remove repeats.

## A set removes repeats, an iterator removes the slice

A map with empty struct values keeps each tag once. strings.SplitSeq
yields the parts without building a slice, and maps.Keys gives the keys
as an iterator.

## Collect sorted

Skip empty tags after trimming, add the rest to the set, then turn the
keys into a sorted slice in one call from the slices package (slices.Sorted).
