Hints for this exercise, from far to near. Take one at a time.

## Look at the parameter type

The board comes in as a pointer to an array, so the function works on the
caller's array itself. The exercise asks for a version that does not.

## Arrays are copied on assignment

If the parameter is an array and not a pointer to one, the caller's array
is copied on the way in. Changing it then only changes the copy.

## Change the signature

Take the board by value and drop the dereference where it is returned.
The body that sets the mark at pos can stay as it is.
