Hints for this exercise, from far to near. Take one at a time.

## Two plain counters are updated at once

The race report points at the increments in Record. The totals can also
come out too low without -race, because ++ is a read followed by a write.

## Atomic types do the update in one step

The sync/atomic package has integer types (atomic.Int64, atomic.Int32)
whose methods are safe to call from many goroutines. Their zero value is ready, and every access goes
through a method.

## Change the fields, then the three users

Give both fields an atomic integer type matching int64, use its Add method
in Record, and its Load method in the two getters.
