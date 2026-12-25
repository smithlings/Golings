Hints for this exercise, from far to near. Take one at a time.

## Start with the carrier's shape

Write structs that look like the JSON and leave out every key you do not need. In
them, an amount is a string and a date is a string, because that is what arrives.
Decode into those first and print what you get.

## Missing, null and empty

Decoded into a string, all three leave "". For a price that is good enough: none of
them is an amount. For fuel_surcharge, missing and null are allowed and "" is not, so a
string cannot tell you. A field of type *string can: it stays nil unless there is a text.

## Money never has to be a float

19.99 * 100 is 1998.9999999999998 as a float64, and a conversion to an integer cuts
that to 1998. Work with the text. First make sure that it looks as promised, with
something in front of the point and two signs behind it: "19.9" is not 199 cents. Then the
digits without the point are the number of cents. Check that each sign is a digit from 0 to
9, because strconv also accepts a + or - in front.

## Say where, one step at a time

The function that reads an amount knows the text, its caller knows the key, and the
loop knows the id of the option. Each of them can wrap the error and add what it
knows.
