Hints for this exercise, from far to near. Take one at a time.

## Read the error for Cents and Celsius

Cents is declared as int64, yet the compiler says it does not satisfy
Number. Look at how the Number constraint is spelled.

## A named type is not its underlying type

A plain term in a union matches exactly that type. Cents is a different
type that happens to have int64 underneath.

## Widen each term

Put the tilde in front of every type in the union, so that any type with
that underlying type is accepted. Do it for all three, not only the ones
the tests use today.
