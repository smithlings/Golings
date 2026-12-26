# Key

## 1
verdict: broken
cue: goroutine-exit
The context of a request ends as soon as its handler returns, and this handler returns
at once. The mail needs ten seconds, so it is stopped with "context canceled" nearly
every time.

Passing r.Context() on is usually right, which makes this one hard to see. It is right
for work the visitor waits for. This work goes on after the answer, so it needs a
context that outlives the request and has a limit of its own, made inside the goroutine.
If the handler waited for the mail, r.Context() would be the right one. With a fast mail
server in the tests the mail often gets through before the end. In production the
log fills up with "context canceled", which looks like visitors who closed the page.

## 2
verdict: fine
cue: unsynchronised-sharing
Many goroutines use this map at once, and none of them writes. Reading a map from
several goroutines is safe. A race needs at least one writer, and the map is filled
before the server takes its first request.

A lock here would do no harm and would make the next reader look for the writer. The
answer flips on the day somebody adds a handler that changes a fee: from then on
every read needs the lock too, including this one. In real code, check that the map
is not exported and search for assignments to it. A map that is loaded again every
hour looks just like this one at the place where it is read.

## 3
verdict: broken
cue: untrusted-input
The limit is checked after io.ReadAll has put the whole body into memory. Someone who
sends 2 GB does not get a 413. The process runs out of memory, and the desk goes down
with it.

The check makes the handler look careful, so ask when it happens. The size has to be
limited while reading. http.MaxBytesReader(w, r.Body, maxPhoto) wraps the body in a
reader that returns an error once more than maxPhoto bytes have come in, so ReadAll
stops there. Looking at r.ContentLength is not enough, because a
client can leave it out. The code would do behind a proxy that already limits
bodies. A test with a 3 MB photo gets its 413, so the tests are green.

## 4
verdict: fine
cue: unclosed-resource
Nobody closes r.Body, and nobody has to. In a server, net/http closes the request
body after the handler has returned. The rule you know from the client is about the
response body, which arrives on your side and is yours to close.

The two are both called Body, so the habit spreads, and a defer r.Body.Close() here
does no harm. The other thing to ask is how much the decoder may read.
Here the only sender is the clinic's own machine with less than a kilobyte. If the
address were public, this would need a limit. The place to worry about Close is a
handler that calls another service.

## 5
verdict: broken
cue: copied-value
WriteHeader has the receiver r statusRecorder, without a star. The call works on a
copy, sets the status in that copy and throws it away. The browser gets its 404, and
the log says 200 for every request, on the day somebody needs the log.

It is easy to miss because half of the method works: the copy holds the same
ResponseWriter, so the code still reaches the browser. Only the plain field is lost.
With func (r *statusRecorder) and rec := &statusRecorder{...} the log is right.
A value receiver would be fine if status were a pointer or a map. When a method
assigns to a field of its receiver, look for the star.

## 6
verdict: depends
cue: untrusted-input
The fact that flips it is whether every request passes a proxy that sets X-Real-IP
itself. If so, the header holds the address the proxy saw, and the check works. If
anyone can reach this server directly, or the proxy passes on what the visitor sent,
then one line with curl opens the staff pages.

A header is text from outside until someone you trust has overwritten it. You cannot
see that in Go code. It is in the settings of the proxy and the firewall, so ask who
runs them. It often starts out right and breaks later, when a second way to the
server is opened for a test. A login does not depend on any of this.

## 7
verdict: broken
cue: typed-nil
check returns a *FieldError. For a complete form that is a nil pointer, and it is
assigned to err, which is an error. An interface that holds a typed nil pointer is not
nil itself. So err != nil is true and every complete form gets 422.

Nothing looks wrong on the page, since check returns nil in plain sight. What gives it
away is the return type: a concrete pointer that ends up in a variable of an interface
type. If check returned error, the same body would be right. So would a new variable:
if fe := f.check(); fe != nil compares two pointers. The mistake often arrives when
somebody shortens such a check to use err again.

## 8
verdict: fine
cue: map-order
Ranging over a map gives a different order each time, but this code never ranges over
perRoom. It hands the map to encoding/json, which sorts the keys. The same numbers
always give the same text.

The loop above runs over a slice and only counts, so its order does not matter either.
The answer flips if you build the text yourself, with a range over the map and
Fprintf, or if you first turn the map into a slice of rooms without sorting it. Then
the screen flashes every five seconds although nobody has moved. The error of Encode
is ignored too: a map of ints always encodes, and if the screen has gone there is
nobody to tell.

## 9
verdict: broken
cue: check-then-act
Free and Put each take the lock, and between them nobody holds it. The insurer needs a
second. Everyone who asks for nine o'clock in that second finds it free, gets a 201,
and the last Put wins. The other patient is not in the diary.

Two safe calls do not make one safe step, and the race detector stays quiet because
every access is locked. The check and the change have to happen under one lock, for
example in a method that puts the patient in and reports whether the slot was free.
Do not hold the lock while you ask the insurer: ask first, then try to take the slot.
Without the slow call the gap is small, and it is still there.

## 10
verdict: broken
cue: goroutine-exit
Somebody knew that r.Context() ends with the request and used WithoutCancel. The timeout
is sensible too. But the defer belongs to the handler and not
to the goroutine. The handler returns at once, cancel runs, and the mail stops with
"context canceled" as if nothing had been repaired.

Ask of every defer which function it waits for. Move the two lines into the goroutine and
the code is right: the mail then has its 30 seconds, and cancel runs when it is done. The
same two lines are also right in a handler that waits for the work. Reviewers often trust
a fix that names the right problem. Check what ends the context now.
