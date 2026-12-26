Hints for this exercise, from far to near. Take one at a time.

## Find which table rows get a wrong answer and no error

Run the test and look at the inputs that fail. Some bad inputs come back as
a plain size with no error at all.

## A recover catches every panic, not only your own

The helper is written so that bad input panics, and ParseSize recovers.
Whatever else goes wrong in the helper is caught by the same recover, and
the code only deals with one kind of panic value.

## Return errors instead

Make parse return the size and an error, and let ParseSize check it and add
context. Replace the digit loop with something that cannot run past the end
of the string, and delete panic, recover and the badSize type. Multiplying by
the unit can overflow without any error, so check that the product fits first.
