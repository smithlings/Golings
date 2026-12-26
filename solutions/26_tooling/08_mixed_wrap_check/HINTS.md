Hints for this exercise, from far to near. Take one at a time.

## Run the test and compare the findings with the expected ones

Several findings are missing. Look at how formatsError decides whether an
argument is an error, and what the header says about names and types.

## The checker looks at names, not types

A variable can be called err and hold a string, and an error can have any
name. formatString shows how to ask about an expression: info.Types[...] has an
entry for each one, with its Value if it is a constant, and always with its Type.
errorType, at the top of the file, is the interface to test against.

## Test the type of each argument

For each argument, take the Type from info.Types and give it to types.Implements,
together with errorType. That replaces the comparison with the name err.

## Answer from the callers

For ANSWER, follow each finding to the code that receives the error. Only where
some caller checks it with errors.Is or errors.AsType does the missing wrapping
change what happens.
