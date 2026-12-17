Hints for this exercise, from far to near. Take one at a time.

## Only one key is compared

The comparison looks at Major in ascending order and nothing else. Sorting
newest first needs a different direction and more keys.

## Chain keys with cmp.Or

cmp.Or returns the first comparison that is not zero, so you list the keys
in order of importance and the later ones only decide ties.

## Direction

Swap the two arguments of cmp.Compare for the keys that sort descending,
Major and Minor. Name stays in the normal order and goes last.
