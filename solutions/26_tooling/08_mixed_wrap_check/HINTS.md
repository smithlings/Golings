Hints for this exercise, from far to near. Take one at a time.

## Run the test and compare the findings with the expected ones

Several findings are missing. Look at how formatsError decides whether an
argument is an error, and what the header says about names and types.

## The checker looks at names, not types

A variable can be called err and hold a string, and an error can have any
name. The type information that go/types recorded for every expression is
already passed in, together with the interface to test against.

## Test the type of each argument, then answer from the callers

Look up each argument's type in info and ask whether it implements the error
interface, with types.Implements. For ANSWER, follow each finding to the code that receives the
error: only where some caller checks it with errors.Is or errors.As does the
missing wrapping change what happens.
