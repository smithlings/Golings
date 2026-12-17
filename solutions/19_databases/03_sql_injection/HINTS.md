Hints for this exercise, from far to near. Take one at a time.

## Try the attack string
Run the test and see which name breaks the query. Look at how the name gets
into the SQL text.

## Values must not become SQL text
Joining the name into the query lets the input change the shape of the query.
A placeholder keeps the value apart, because the driver sends it separately.

## Use a placeholder and pass the name as an argument
Replace the quoted concatenation with a single ? in the query, and pass name
as an extra argument to QueryContext.
