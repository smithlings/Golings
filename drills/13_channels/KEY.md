# Key

## 1
verdict: broken
cue: goroutine-exit
When a warm tank is found, TooWarm returns and nobody receives any more. The goroutine
in tanks wants to send the next number, and it waits for ever. In summer that is one
more goroutine every minute, and each keeps its memory.

The goroutine closes its channel with defer, which looks tidy, but it never gets that
far. Nothing goes wrong on a day without a warm tank, because then the loop takes all
the numbers. This one would need a way to hear that nobody listens any more. A plain
loop over the numbers is best, or an iterator, which stops together with its loop. In
real code the early return is often added a year later.

## 2
verdict: fine
cue: goroutine-exit
Say aloud what can happen to the goroutine. The pump beats: the empty case takes the
beat, and the loop starts again with a new ten seconds. The pump breaks: after ten
seconds comes the alarm, and return. The keeper stops: ctx.Done, and return. There is no
state in which it waits for something that may never come.

The empty case looks like something forgotten, and the channel is never closed. Neither
matters here, because the goroutine does not depend on the channel for its end. Making a
new timer in each round is fine too, since Go 1.23 frees timers that nobody uses any
more. In real code, check each case of a select in this way, one after the other.

## 3
verdict: broken
cue: typed-nil
cell takes an any, and any is an interface like every other one. The call puts a nil
*Date into it. The any then holds the type *Date, so v is not nil. The table says
"<nil>" for a new lift, and nobody sees "never".

The bug is not in the way the check is written. It comes too late, after the pointer has
lost its type to the interface. Check l.Serviced == nil in Row, where it is still a
*Date. In real code you meet this with everything that takes any: table helpers,
loggers, templates, and arguments for a database. No error type is needed for it.

## 4
verdict: depends
cue: goroutine-exit
The open fact: does read return at some point if the sensor never answers? If it gives
up by itself, say after a minute, the goroutine puts its value into the channel and
ends. The channel has room for one value, so this works although nobody receives it. If
read can wait for ever, one goroutine stays behind each minute, for as long as the
sensor is broken.

The select ends the waiting of the caller, and not the work. Nothing in Go can stop a
goroutine from outside. A read that takes a context or a deadline would settle it. In
real code this wrapper is often put around a library that has no time limit, and it
hides the leak well.

## 5
verdict: fine
cue: goroutine-exit
The goroutine has no end, and it needs none. There is one of it, because main calls
KeepLit once, and the light has to be looked after for as long as the program runs. When
the program ends, so does the goroutine.

An endless loop behind go is worth a question: how many of these can there be after a
month? Here the answer is one. If it were started for each tank that is filled, or for
each request, the same lines would be a leak. It also has nothing to finish at the end,
such as a file that must be written. In real code a comment, "runs until the program
ends", saves the next reader from asking again.

## 6
verdict: depends
cue: unsynchronised-sharing
The open fact: does Print call the function from several goroutines at once? If the
calls come one after the other, the sum is right. If each of the four printers has its
own goroutine and calls whenever it is ready, two calls can read the same total, and one
of the two additions is lost. The bill is then too low, on some days.

A function that you hand over runs wherever the other side likes. Good documentation
says so, as net/http does for handlers. If it says nothing, lock a mutex at the start of
the function that you hand over, and unlock it at the end. Writing `total += sheets` in
one line would not help, because that is a read and a write as well.

## 7
verdict: broken
cue: goroutine-exit
All tanks are fed and FeedAll returns, so it looks right. The three goroutines are still
there. A range over a channel ends when the channel is closed, and nobody closes next.
That makes three more every hour, over 26,000 in a year.

The WaitGroup counts tanks and not goroutines, and so it cannot notice. Add
`close(next)` after the loop that sends. It is better still to start the three with
wg.Go and to drop Add and Done. Then Wait waits for the goroutines themselves, and a
forgotten close shows up at once, because FeedAll hangs in the first test. In real code,
prefer the form in which a mistake is loud.
