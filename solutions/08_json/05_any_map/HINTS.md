Hints for this exercise, from far to near. Take one at a time.

## Read the error message

It prints the type the value had when RetryLimit looked at it. Compare
that with the type the code asked for.

## JSON numbers decode as one type

When decoding into any, every JSON number arrives as a float64, whole or
not. The type assertion to int can never succeed on decoded JSON.

## Assert float64, then convert

Assert the value as a float64 and convert it to an int when returning. The
missing key and wrong type cases already return errors.
