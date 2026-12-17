Hints for this exercise, from far to near. Take one at a time.

## The tests call New with different numbers of arguments

New(5) and New(10, WithBurst(2)) cannot both compile against a signature
with exactly two parameters. Think about what type could stand for "zero or
more settings".

## An option is a function that changes the Limiter

Define a named function type that takes a *Limiter, and write WithBurst so
it returns one that sets the burst. New accepts any number of these after
rate.

## Set defaults first, then apply the options

Build the Limiter with burst equal to rate, run each option on it, and only
then fill the token count from the final burst. If tokens are set before the
options run, WithBurst has no effect on how many calls pass at once.
