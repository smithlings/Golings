Hints for this exercise, from far to near. Take one at a time.

## The compiler says < is not allowed

`any` admits types that have no order, so comparing two values of T is
an error. Look at what the constraint promises.

## A constraint for ordered types

The cmp package has one that covers integers, floats and strings. Swap it
in for `any` on T.

## The built-ins may do the whole job

min and max work on any ordered type. Clamping is a max against the low
end and a min against the high end, so the body can be one line.
