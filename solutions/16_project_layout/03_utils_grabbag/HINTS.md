Hints for this exercise, from far to near. Take one at a time.

## Count what is in utils

It holds two unrelated things: a slug function and a reading time
function. Each should become a package named for what it does.

## The package name becomes part of the call

Once slug and readtime are separate packages, the function names no
longer need to repeat them. Slugify becomes Make and ReadingTime becomes
Estimate, and the application code goes under internal.

## Move each function with its own constants

Create internal/slug and internal/readtime, each with its function and
whatever it needs, such as the words-per-minute constant. Delete utils,
then change the imports and the two calls in main.go.
