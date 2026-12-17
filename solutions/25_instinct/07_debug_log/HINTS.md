Hints for this exercise, from far to near. Take one at a time.

## Compare the report with the expected one, line by line

Run the test and look at which numbers differ, and which routes they belong
to. Before touching any code, write down in LOG.md what you think and how
you will check it.

## Rule things out in order, and log each one

Counts, error rates and skipped lines come before percentiles, so check
whether the lines reach the stats intact. Each check goes in as its own
entry with all four sections, including what you ruled out. A small attempt
counts.

## Find the number that is wrong and work it by hand

Take one route with a wrong percentile and compute the answer on paper from
the definition in the Percentile comment: the smallest value that at least p
of the requests were as fast as. Compare that with how percentile turns p
into a position, and with a route that happens to be right.
