Hints for this exercise, from far to near. Take one at a time.

## How do 30 euros come about?

The prices went from 2 and 20 euros to 5 and 50. The driver stayed for 15 hours. Write down which price Fee reads first, and which one after the change.

## Two correct reads

Each Load is safe, and between the two there is a gap. An Update fits into it. What
would you have to read in one step?

## One version for one car

Keep both prices in one struct and swap the struct as a whole. A Fee takes one version and
works with it to the end. If it asks for the present version again, the gap is back.

## A lock would do it too

With a mutex, copy both prices while you hold it, and let it go before you ask the gate. That is
the easier way when a change depends on the old value. The pointer is for data that many
read and few replace: no reader ever waits. For a car park, both are fast enough.
