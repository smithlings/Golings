Hints for this exercise, from far to near. Take one at a time.

## Read the error message

It prints the type the value had when number looked at it. Compare that with
the type the code asked for. Then print the account ID you get with that
type, and compare it with the input digit by digit. The repair that comes to
mind first is right for one of the two functions.

## The digits are lost while decoding

Once a number is a float64, no conversion brings its last digits back. So the
number must not become a float64 in the first place. Look up what the setting
named at the top puts into the map instead.

## Keep the text, convert it yourself

A json.Number is the text from the input, so no digit is lost. Ask the map for that type
instead of int64. Its Int64 method returns an error for a fraction and for a number that is
too large, so pass that error on. Before you decode, let json.Valid look at all of the input.
