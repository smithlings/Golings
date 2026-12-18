Hints for this exercise, from far to near. Take one at a time.

## Look at how the goroutines hand back results

All of them append to one shared slice. Concurrent appends race, lose
values, and put them in finishing order.

## Elements are separate variables

When you know how many results there will be, you need no lock.

Goroutines that write different elements do not race. For that, the slice
has to exist at full length before any goroutine starts, and each
goroutine needs to know its own position.

## Allocate first, then write by position

Make the slice with the same length as files, range with both index and
file, and have each goroutine assign to its own slot. Nothing needs a lock.
