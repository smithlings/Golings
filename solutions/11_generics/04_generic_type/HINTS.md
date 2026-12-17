Hints for this exercise, from far to near. Take one at a time.

## One method does not match the others

Compare the receiver of Add with the receivers of Has and Len. The
compiler error names T as undefined.

## A generic type needs its parameters on the receiver

Set alone is not a type you can attach a method to. Every method writes
the type with its parameter list, and that list also declares the name T
for the body.

## Copy the receiver shape from Has

Give Add the same receiver form as its neighbours, a pointer to Set with
T in brackets. Nothing else in the file changes.
