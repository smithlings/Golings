Hints for this exercise, from far to near. Take one at a time.

## Two sentences on paper

Draw Accept and Close as two lists of steps next to each other. Mark the step in Accept after
which the order is promised, and the step in Close after which no promise may be given.
Now let the two lists run into each other in every way you can think of.

## Waiting and promising are two things

An Accept that waits for a place has promised nothing. Can you write it so that all the
waiting comes first? Then the step that promises never has to wait, and may hold a lock.

## A place is not the order itself

A channel with room for n entries can count places, as in 13_channels/04. Whoever has a place knows
that there is room for the order, so putting it into the queue cannot block. What does
somebody who waits for a place have to hear about, besides a free place?

## The cook

He takes orders until the queue is closed and empty. When the time is up, he starts no more, and
everything he takes out from then on goes into the list. Look at what he returned for the
order he was just working on.
