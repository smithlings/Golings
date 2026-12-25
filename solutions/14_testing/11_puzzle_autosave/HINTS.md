Hints for this exercise, from far to near. Take one at a time.

## One rule at a time

Make the pause work first, and let a save take no time. Then add the limit. What does a key do to
the first clock, and what to the second?

## Who knows the text?

Keys, clocks, the end of a save and Close all come at their own time, and all of them want to know
what is saved. Either they share it behind a lock, or they all tell one goroutine. You know a
statement that waits for the first of several things (13_channels/03).

## A save that takes long

Whoever runs save is busy until it ends. If the same goroutine should hear keys meanwhile, somebody
else has to run it and say when it is done. Then write down what is true when a save starts, and
not when it ends: which text is on its way, and that nothing newer is there yet.

## After Close

If Close closes a channel, remember that a closed channel is always ready. How do you stop listening
to it? A variable that holds a channel can be set to nil, and a nil channel is never ready: a select
passes over that case. The loop still has to wait for the save that is running.
