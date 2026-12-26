Hints for this exercise, from far to near. Take one at a time.

## Ask of each name how long it has to live

Go through the names above Slip one at a time. Does the next order need what this
one left there? If not, the name has no reason to stand outside.

## One name at the top may stay

palletGrams is the same for every order and nothing ever changes it. There is a form
that says so, and the compiler then holds everybody to it.

## The weight needs a type of its own

A weight that starts with := and a plain number is an int, and kilos wants an int64.
There are two good ways. Declare it with its type, as with var wheels uint8 = 4. Or
convert what you multiply, and := takes the type from there.

## Two numbers, two errors

Slip reads one number now, and the weight is the second one. The error from strconv only tells
you that something is wrong. Which of the two at the top do you return after the first
strconv.Atoi, and which after the second?
