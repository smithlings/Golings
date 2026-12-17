Hints for this exercise, from far to near. Take one at a time.

## Count what you have before you append

Print the length of the slice just before the loop. append adds after the
existing elements, whatever their value.

## make with one number sets the length

make([]int, n) gives a slice that already holds n zeros. Appending then
puts the squares after them.

## Say length and capacity separately

Ask for a length of zero and a capacity of n. The slice starts empty, has
room for exactly n values, and append fills it without reallocating.
