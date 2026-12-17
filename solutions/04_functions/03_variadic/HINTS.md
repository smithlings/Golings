Hints for this exercise, from far to near. Take one at a time.

## Read what the compiler says about the argument

InvoiceTotal passes a slice where Total expects individual ints. The
header says a slice is not converted automatically.

## Spread the slice

A slice can be handed to a variadic parameter if you mark it. Add the
marker described in the header right after the slice in the call.
