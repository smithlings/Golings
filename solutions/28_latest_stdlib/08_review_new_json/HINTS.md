Ask for one hint at a time. They say how to read, not what is wrong.

## Go through the list, not through the diff
The full list is in `go doc encoding/json`, under "Migrating to v2". Most of what a new
package changes is not in the changed lines. Take one difference at a time
and look for a place in the whole file that it touches.

## The comments know more than the code
They say what the programs of the garden centres do. For each difference, ask what such a
program sends or receives now, and what it makes of it.

## Look at the values of the tests
Every test is green. Which plants, prices and orders do not turn up in them?
