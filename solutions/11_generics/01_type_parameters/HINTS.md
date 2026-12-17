Hints for this exercise, from far to near. Take one at a time.

## Read what the signature is fixed to

IndexBy names User and string in its signature, so the compiler rejects
anything else. Look at which parts of the signature a caller should be
able to choose.

## Add type parameters before the normal ones

Square brackets after the function name introduce them, each with a
constraint. The map key has to be usable as a map key, so `any` is too
loose for it.

## Replace the concrete types

Make the key type comparable and the item type unconstrained, then use
those two names for the items, the key function and the returned map,
including the make call. Callers need no type arguments.
