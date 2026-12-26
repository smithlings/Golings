Hints for this exercise, from far to near. Take one at a time.

## When does the counter start from zero?

Follow what happens each time the returned function is called. Look at
where the counter variable is declared in relation to the function that
gets returned.

## State needs a longer life

A variable inside the returned function is created afresh on every call,
so it can never remember anything. A closure remembers variables from the
function around it.

## Move the declaration out

Declare the counter in NewIDGenerator, before the return, so each call to
NewIDGenerator gets its own, and let the returned function increment it.
