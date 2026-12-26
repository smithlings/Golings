Hints for this exercise, from far to near. Take one at a time.

## What is a goroutine doing most of the time?

Follow one of them for one letter, second by second. When does it need a processor? Which part would go
better with more goroutines, and which part would not?

## Two kinds of work, one number

fetch and read stand in one line, so one number decides about both. The test says how many of each
went on at the same time. What do you want for the one, and what for the other?

## Two limits next to each other

In 13_channels/04 a buffered channel counts the places. Nothing speaks against two of them. A
goroutine takes a place of the first kind, does the part that waits, and gives it back before it asks
for a place of the second kind. How many goroutines there are does not matter then.
