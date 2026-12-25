# Key

## 1
verdict: broken
cue: captured-variable
batch is declared above the loop, so there is only one, and every goroutine reads
it after it has waited for its turn. By then the loop has usually moved on. The
last batch is sent several times and most bikes never get their update.

With batch := bikes[:n] inside the loop the code would be right. With 20
bikes or fewer there is one batch and no bug, so a small test passes. In real
code the race detector finds this at once if a test uses more than one batch.

## 2
verdict: broken
cue: unbounded-wait
The mutex is locked for the whole of Of, and that includes ask. While one visitor
waits a minute for a slow station, every other visitor stands at p.mu.Lock(), also
those whose price is already in the map.

Lock followed by defer Unlock is a good habit, and it hides how long the lock is
held. Look for a network call, a file or a sleep between the two. If ask only
looked in memory, this would be fine. The usual repair unlocks before the call
and locks again to store the price, and then two visitors may ask the same
station twice, which costs little. In a real server one slow machine shows up as
the whole site hanging.

## 3
verdict: fine
cue: check-then-act
Add changes the number and returns the new value in one step, so each rider gets a
number of their own. Exactly the riders with 1 to 100 ride free, in whatever order
they arrive.

It looks as if a check is missing, because the counter runs on past 100. Nobody reads it
for anything else, so that does no harm. If the owner wants to see the number of free
rides, she needs the smaller of the counter and 100.

## 4
verdict: broken
cue: unsynchronised-sharing
Both goroutines assign to the same err. If the bikes fail after one second and the
price arrives after two, the nil of the second replaces the error of the first.
The visitor sees a page with 0 bikes at a station that may be full.

This is a data race, and go test -race reports it as soon as a test calls LoadPage.
wg.Wait makes it safe to read err afterwards, but does nothing about two writers
before that. The two fields of page are fine, because each has one writer. Without
the race detector the tests often pass, since both calls succeed or the failing one
is last. In real code the shared err is often declared twenty lines higher, for
something else.

## 5
verdict: depends
cue: goroutine-exit
The fact that flips it is how often KeepFresh is called. Called once when the
program starts, the goroutine should live as long as the website does, and an
endless loop is just what is wanted. Called for each visitor, or each time the map
is opened, every call leaves another goroutine that asks all stations once a
minute until the program is restarted.

The cue is a go statement around a loop without an end. Say out loud what makes it
stop. "The end of the program" is a good answer if there is one of them. In real
code such a call starts in main and later moves into a handler, and the first sign
is that the stations complain about the traffic.

## 6
verdict: fine
cue: check-then-act
The customer takes the bike first and pays afterwards. The check and the bikes--
are inside one lock, so the last bike goes to one person, and nobody else reaches
charge. If the card is refused, the bike goes back.

Two locks and a counter that goes down and up again look clumsy next to a single
defer. The gap is there on purpose: the slow call runs without the lock, so other
customers do not wait for it. The answer flips if hearing "no bikes" too early
were not allowed, and the text says that it is. A program that crashes during
charge loses its count, so real systems give a reservation an end time.

## 7
verdict: broken
cue: goroutine-exit
CloseDay returns as soon as the report is saved. Then main ends, and a Go program
does not wait for its other goroutines. The mail is cut off while it is being
sent, or never starts. If it fails for another reason, nobody hears of that
either, because go throws the result away.

In a server that keeps running, the same line would send the mail, and only the
lost error would be left to worry about. The word to look for in the text is
"ends". Here nobody is waiting for speed at midnight, so calling mail without go
is enough. Real programs hide this well: on a developer's fast network the mail
sometimes gets out in time.

## 8
verdict: broken
cue: unsynchronised-sharing
Two goroutines share one err, and whoever finishes last decides what is in it. If the
bikes fail at once and the price arrives a second later, the nil of the second
replaces the error, and the visitor sees 0 bikes.

The mutex makes each write safe, so go test -race has nothing to report. It does not
say which write should count. Somebody may have added it to silence the race detector,
and the warning went away while the bug stayed. Two variables and errors.Join, or an
if e != nil before the assignment, would be right. When you see a lock in real code,
ask what should be true after both have run, in either order.

## 9
verdict: fine
cue: captured-variable
bike belongs to the for line, and since Go 1.22 that means a new variable in each
iteration. Each goroutine has its own bike. The appends to failed are under the mutex.
The sort and the return read failed without it, and that is fine as well: Wait has
returned, so no goroutine is left that could write.

A variable declared above the loop would be shared by all of them. Older advice says
to write bike := bike first, which is harmless and no longer needed. The order of
failed depends on who finishes first, and the sort takes care of that. Without
the lock around append this would lose entries, even though each goroutine adds a
different bike.

## 10
verdict: broken
cue: check-then-act
Every access to s.bikes is under the lock and the race detector stays silent. The
decision is still old by the time it is used. Two customers see one bike, both pay
during the seconds that charge takes, and the station ends with -1 bikes.

Each lock is right and the pair is not. Ask whether the check and the change happen
under the same lock. Here a whole call to the card company fits in between. Taking the
bike first, and putting it back when the card is refused, closes the gap. If only one
goroutine could ever rent, for example at a single ticket desk, this would be fine. In
real shops the gap is a few milliseconds, so it shows up on the busiest day of the year.
