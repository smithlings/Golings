Hints for this exercise, from far to near. Take one at a time.

## Whose work is the fetch?

Draw a time line with three visitors and one fetch. Let the first visitor leave after a
second. Which lines end there, and which go on?

## What does a newcomer need to find?

Someone who comes in the middle of a fetch has to see that it is under way, and has to
get a signal when it is over. How do you tell any number of goroutines at once that
something is done? Chapter 13 has a signal that every receiver sees.

## Each visitor waits for two things

He waits for the page or for the end of his own ctx, whichever comes first. The lock is
only for looking into the map, never for waiting.

## The end of a fetch has an order

Decide what happens to the entry in the map when the fetch failed, and do it before the
visitors hear about it. Do the same when fetch panics: which goroutine is that, and who
catches it there? The header shows recover, which has to be in that goroutine.
