Hints for this exercise, from far to near. Take one at a time.

## Split first

Start by splitting the line at the colon. strings.Cut also tells you
whether the colon was there, which covers the "ada" case.

## Then convert the level

The part after the colon is text. Turn it into a number, and check the
error you get back, since "x" is not one. An empty string fails here too.

## Build the answer and the errors

Upper-case the name and print it with the level in the required shape using
Sprintf. For a line without a colon, use fmt.Errorf with %q, so the input
appears in quotes.
