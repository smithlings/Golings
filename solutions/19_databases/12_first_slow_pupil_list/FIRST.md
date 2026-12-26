# First move: a bigger database machine

A message from the operations team of a group of music schools:

> Since the Leeds branch took over another school in September, its pupil list takes
> nine seconds to open. Leeds went from 60 pupils to 1,800. York has 40 and its list
> is there at once. It is just as slow at seven in the morning as at noon. All other
> pages are fast, and nothing was released that week. The database runs on a machine
> of its own. Its processor is never above 5%, but we would like to order a bigger one
> before the new term. Can you confirm that this is the right thing to do?

You can run any of these checks. They do not cost the same, and one check can
decide what the next one is worth.

Checks:

a. Look in the database's slow query log, which keeps everything over 100 ms. (2 minutes)
b. Find the page in the web server's log, which has the total time and the time spent on the database. (1 minute)
c. Move the database to a machine twice the size and measure again. (a day, and a night of maintenance)
d. Read all the SQL in the program and compare it with the indexes. (half a day)
e. Open the page in a test, on a copy of the data, and log each call to the database. (1 hour)

Causes:

1. A missing index, so that the database reads a whole table, and one query takes much longer for a large branch than for a small one.
2. A query inside a loop, so that many quick ones add up.
3. Too few connections in the pool, so that requests wait for each other.
4. A slow template, which takes long to turn 1,800 lines into HTML.

Before each move, write what you expect to see. Then write the letter of one check,
and the runner shows what it returns. Take as many moves as you need, and name the
cause when you are sure.

## Move 1

Expect: nearly all of the time goes to the database
Check: b

## Move 2

Expect: one slow query if an index is missing, and nothing if there are many quick ones
Check: a

## Move 3

Expect:
Check:

## Move 4

Expect:
Check:

## Move 5

Expect:
Check:

## Cause

Cause: 2

## Next time
