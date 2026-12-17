Hints for this exercise, from far to near. Take one at a time.

## Follow ErrNotFound through the file

It is declared and used in a comparison, but find where Name could ever
return it.

## The sentinel must be inside the error, and checks must look inside

Name builds a fresh error with only the same text, and Greeting compares
with ==. Neither of those can find a wrapped value.

## Wrap it with %w and test with errors.Is

In Name, put ErrNotFound in the chain with the %w verb, keeping the message
the test expects. In Greeting, replace the == comparison with errors.Is.
