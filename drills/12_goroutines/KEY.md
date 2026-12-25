# Key

## 1
verdict: fine
cue: unsynchronised-sharing
All goroutines write to one slice without a lock, and still no two of them touch the
same memory. Each one has its own i and so its own element. The slice itself, where it
begins and how long it is, is only read. wg.Wait makes sure that everything is written
before the caller looks at it.

With append in place of the index it would be a data race, because append changes the
length that all of them share. In real code this form is the simplest way to collect
results in order. A mutex would be allowed and would bring nothing.

## 2
verdict: broken
cue: shared-backing-array
Each goroutine has its own variable label, but all of them point to the memory of buf.
append sees that there is room and writes there, always from the start. While one label
waits for the printer, the next goroutine writes over it. Customers get envelopes with
the wrong file name, or with half of one and half of another.

No variable is assigned by two goroutines, so the code looks clean at first. The shared
thing is the array behind the slice. Make the slice inside the goroutine. A buffer of
200 bytes costs almost nothing. In real code, buffers are often reused for speed, and
that is only right while one goroutine at a time uses them. `go test -race` reports this
one.

## 3
verdict: broken
cue: typed-nil
The slice literal turns each pointer into an Alarm. The nil *Siren becomes an Alarm that
holds the type *Siren, so `a != nil` is true for it. Ring then uses a field through a
nil pointer, and the program panics in an emergency.

The check in the loop shows that somebody has thought of the missing siren. It asks the
interface, and the interface is not nil any more. Ask the pointer, in NewPanel: append
the siren only if it is not nil. Then the list holds only alarms that exist, and the
loop needs no check. In real code the same thing happens with optional loggers and
caches that are handed over as pointers.

## 4
verdict: fine
cue: unsynchronised-sharing
The second loop reads sum in many goroutines and without the lock. That is allowed,
because nobody writes to it any more. The first wg.Wait stands between the last write
and the first read, and it makes sure that every goroutine of the second loop sees the
finished sum.

A variable that is locked in one place and not in another is a very good reason to look
closely. If somebody removed the first Wait to save time, it would be a data race and a
wrong average. In real code a short comment at that Wait helps.

## 5
verdict: broken
cue: nil-map-write
make creates the outer map only. The map for a year has never been made, so
r.years[2026] gives the zero value of its type, and that is a nil map. Writing a day
into it panics on the very first measurement.

The constructor makes the code look finished. With maps in maps, every level has to be
made, and the inner ones when a new year begins: if r.years[year] is nil, put an empty
map there first. A struct as the key, with the year and the day in it, needs one map and
no such step. In real code this often works in the tests, because they fill in the year
by hand.

## 6
verdict: broken
cue: unsynchronised-sharing
Both goroutines read and write q.files, and nothing keeps them apart. If they call Next
at the same moment, both can take the same first file, and it is printed twice. With one
file left, both can see a length of 1, and the slower one then panics.

That the queue is complete before the start helps only with filling it. Next looks like
a method that reads, and it changes the queue each time. Put a mutex into the Queue and
hold it from the check to the cut, because the two belong together. A channel with the
files in it, closed at the end, does the same. In real code this passes every test in
which one printer works alone.

## 7
verdict: depends
cue: check-then-act
The open fact: can two orders that are worked on at the same time contain the same
picture? If each picture belongs to one customer, no two goroutines ever ask for the
same name, and every picture is paid for once. If two customers order the same view of
the harbour, both can find nothing in the map, and both download it.

The map itself is safe, because every access is under the lock. The gap is between
looking and storing, and it lasts a whole second. Holding the lock during the download
would close it, and then all orders would wait for each other. One lock or one
sync.OnceValue for each name closes it without that. In real code a second download is
often harmless. Here it costs money.
