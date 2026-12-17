Hints for this exercise, from far to near. Take one at a time.

## Run go vet on the package and read the one line

It prints a file, a line and a column, and what the check found. The test
says the same: read this report before you read the code.

## The check is about a format string

Every verb in a format string expects one kind of argument. Vet's message
names the verb and the type it got instead. Look at what the garbled error
shows in place of the value.

## Use the verb that fits a string

In the first error of positive, raw is a string and the verb is %d, which is
for integers. Use %q, as the second error in the same function does, so the
value is quoted.
