Hints for this exercise, from far to near. Take one at a time.

## Count what you have before you append

Print the length of the slice just before the loop. append adds after the
existing elements, whatever their value.

## make with one number sets the length

make([]int, n) gives a slice that already holds n zeros. Say length and
capacity separately: a length of zero, and a capacity of n.

## An upper limit is good enough

Positive cannot know how many numbers it will keep. It does know a number
that the result can never be longer than. Some of that room may stay unused,
and that is cheaper than copying many times.
