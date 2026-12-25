# Key

## album.go:27-28
kind: problem
also: 25, 32
cue: unbounded-wait
This return leaves the function with the lock in its hand. Every photo that is ready after
the bad one waits at Lock for ever, so wg.Wait never comes back, and the customer looks at
a bar that stands still. If the bad photo was the last one to finish, Upload does return,
and nobody notices.

The test for a failure has one photo, so there is nobody else to wait. Put defer
a.mu.Unlock() right after Lock. That is good here because nothing slow comes behind it. In
a function that locks first and sends afterwards, the same defer would send the photos one
after the other again.

## album.go:30
kind: problem
also: 18, album_test.go:14
cue: breaking-change
The links now stand in the order in which the photos were ready, so a small photo comes
before a large one. The comment above says that the page shows them in the order of the
links. Yesterday that was the order of the customer, and today the wedding begins with the
cake.

There is no data race, because the lock is held, and -race stays quiet. What got lost is a
promise that the loop kept without being asked. Give each photo its place: links :=
make([]string, len(photos)), and then links[i] = link. The test noticed it, and it was
changed to sort the links.

## album.go:46
kind: problem
also: 45, 43
cue: unsynchronised-sharing
This reads sent without the lock while the goroutines of Upload write it. That is a data
race, and what the page gets then is not defined. The line itself is old and not marked in
the diff. The change made it wrong, because until yesterday nobody asked during an upload.

A mutex helps only when every reader takes it too. So Lock and Unlock belong here as well,
or sent becomes an atomic.Int64. The test asks only when Upload is done, so -race has
nothing to report.

## album.go:23
kind: fine
cue: captured-variable
The function runs later, and it uses photo from the loop around it. Since Go 1.22 each
round has a photo of its own, so every goroutine sends the right one. link and err are new
in each call as well. If photo were declared above the loop, all of them would share it.

## album.go:37-38
kind: fine
cue: unsynchronised-sharing
failed and links are read here without the lock, and that is in order. Wait returns only
after all goroutines have ended, and what they wrote before is visible then. Nobody writes
any more. Before the Wait it would be a race.

## album.go:22
kind: fine
cue: goroutine-exit
Here nothing limits how many start at once. For a list of any length that would be a
problem, for the server and for the memory. An album has at most 24 photos, and the
description says that the server was asked. Each goroutine ends when send returns.

## album_test.go:26
kind: extra
cue: weak-test
One photo is the only number for which the failure works. With a second photo that is sent
well, this test would stand still in every run in which the bad one is ready first.
