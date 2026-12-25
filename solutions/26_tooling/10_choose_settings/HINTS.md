Hints for this exercise, from far to near. Take one at a time.

## Run go vet on the package and read the one line

It prints a file, a line and a column, and what the check found. The test
says the same: read this report before you read the code.

## An error nobody receives

Building an error does not report it. Some functions exist only for the value
they return, and calling one without using that value does nothing. Follow
positive with a value above max and note what the caller gets.

## Do with this error what the function does with the other one

The error for a value above max is built and thrown away, and the function
carries on to return the number. The check a few lines up has the shape that
is missing here.
