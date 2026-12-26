Hints for this exercise, from far to near. Take one at a time.

## Two plain counters are updated at once

The race report points at the increments in Record. The totals can also
come out wrong without -race, because ++ is a read followed by a write.

## Atomic types do one update in one step

The sync/atomic package has integer types (atomic.Int64, atomic.Int32)
whose methods are safe to call from many goroutines. Their zero value is
ready, and every access goes through a method. If the race report is gone and
the sum is still wrong, look at how many steps Take needs per counter.

## Read and reset together

A Load and then a Store(0) throws away what was added in between. Look
through the methods of atomic.Int64 for one that stores a new value and
returns the old one.
