Hints for this exercise, from far to near. Take one at a time.

## Look at what BadField inspects

Compare that with what Validate returns on the failing paths, and see
how the FieldError is packaged.

## The FieldError is not the outermost error

Validate wraps it with context using %w, so the value BadField receives
is a different type that has the FieldError inside. A type assertion
looks at one layer only.

## Search the whole chain

Use errors.AsType (Go 1.26) or errors.As with a variable to find a *FieldError
anywhere in the chain. If it is found, return its Field; otherwise return
the empty string.
