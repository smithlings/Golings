Hints for this exercise, from far to near. Take one at a time.

## Read the call in the test

The test writes skus.Pluck(f), with the list in front. Pluck is currently a
function that takes the list as its first argument.

## Go 1.27 allows type parameters on methods

The receiver supplies T, and the method can add its own, here for the
result. The header shows the shape on a different type.

## Turn the function into a method on List[T]

Move the list from the parameter list into the receiver. The method then has
only U as its own type parameter, and its body can stay as it is.
