Hints for this exercise, from far to near. Take one at a time.

## Run go vet on the package and read the one line

It prints a file, a line and a column, and what the check found. The test
says the same: read this report before you read the code.

## The check is about copying a lock

A Mutex copied after first use is a different mutex. Vet's message names the
method where a Hits value is copied, and what a method does to its receiver
is what the counts depend on.

## Make the method work on the caller's Hits

Compare the receivers of Hit and Count. One of them receives a copy of the
whole struct, with its own copy of the map header and of the lock, so what
it records never reaches the caller.
