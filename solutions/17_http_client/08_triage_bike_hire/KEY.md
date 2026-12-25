# Key

## 1
verdict: fine
cue: unsynchronised-sharing
Two goroutines write without a lock, and that is safe here. The first one writes
bikes and bikesErr, the second docks and docksErr. No variable has two writers, and
Wait makes sure both have finished before anything is read.

What to look for is one variable that both touch. If both closures assigned to err,
the named result, this would be a data race, and one failure could hide the other.
That version is only a few letters shorter, and it is common, because err is the
name everybody reaches for. The same reasoning allows goroutines that each fill
their own index of a slice.

## 2
verdict: broken
cue: unclosed-resource
For a 504 the function returns before it reaches the defer, so nobody closes that
body. The client keeps the connection for it and cannot use it again. With a
hundred bikes in cellars that is a hundred connections every five minutes, until
the process has no file descriptors left.

The defer is there, which is why the eye moves on. Look at the lines between Do and
the defer: only the check of err belongs there. The limit of ten seconds covers the
wait for the headers. After that, nothing ends this request. A `Timeout` on the client
would free the connection when it fires, but Close is still your job. Tests with a
server that always says 200 stay green.

## 3
verdict: broken
cue: repeated-effect
An error from send does not mean that nothing happened. The payment service can
book the charge and then answer too late, or the connection can break on the way
back. The loop sends the same charge again and the rider pays twice.

Ask of every retry what happens if the first attempt did work. The answer changes
when the service can recognise a repeat, for example by an Idempotency-Key header
that is the same for all three attempts. Then the retry is right and even wanted.
The hire number in the body looks like such a key, but the text says that every
charge is booked. In real code the retry often hides in a shared client or a proxy.

## 4
verdict: broken
cue: query-per-item
The requests run one after the other. 300 bikes at 50 ms each are 15 seconds, and the
map has to open within one. Nothing is wrong with any single line, so do the sum: the
length of the list times the cost of one round.

A request in a loop is not always a mistake. For the four bikes of a family hire this
takes 200 ms, and the simple loop is the right code. What counts is what limits the
length of the list. For a whole district, ask the service for many bikes in one
request, or let ten goroutines share the work. With five test bikes the map opens in a
quarter of a second, so nobody notices.

## 5
verdict: fine
cue: unbounded-wait
http.DefaultClient has no timeout of its own, and that is a good reason to look
twice. The request carries ctx, and the caller ends ctx after two seconds. That
limit covers connecting, waiting for the answer and reading the body, so a service
that stops halfway cannot hold the page.

The question is what ends the wait, not which client is used. With http.Get, or
with http.NewRequest without a context, the same function would wait for as long as
the weather service likes. It also flips if some caller passes a context that never
ends, as a background job easily does. A timeout on the client is a good second
net for that day.

## 6
verdict: fine
cue: unclosed-resource
There is no defer resp.Body.Close(), and there must not be one: the caller still has
to read the body. Closing is handed over together with the io.ReadCloser, and the
text says that the caller does it. When the status is wrong the caller gets no
body, so the function closes it itself, and it does.

The rule is that every body has one owner on every path. The return type tells you
who that is. If this returned a []byte, the missing Close would be a leak. What
goes wrong in practice is a new caller that reads the file and forgets to close it,
so a comment on the function should say so.

## 7
verdict: broken
cue: zero-or-absent
During maintenance the service answers 503 and {"error": "maintenance until 6:00"}.
Do returns no error for that. The JSON is valid, it has no free field, and Free
keeps its zero. The app tells the rider that there are no bikes at a station that
may be full of them.

Two silent steps meet here: a status nobody looks at, and a missing field that
looks like a real 0. An error page in HTML would have failed in Decode, so an API
that is tidy enough to send its errors as JSON is the one that catches you. Check
resp.StatusCode before you decode. If the service sent errors with status 200, you
would need a *int to tell 0 from missing.

## 8
verdict: fine
cue: repeated-effect
A retry after a lost answer is a risk, because the first attempt may have worked. If it arrived and only its answer was
lost, the second one stores the same text at the same address. The archive holds one
report either way, so three attempts are as good as one.

What decides it is the effect of a repeat, and not the retry. PUT is meant to work
like this, but the method is only a promise. The text confirms it: the archive
replaces the report. The answer would flip if the archive added each upload to a
list, or if the numbers could still change, because then a late repeat could put an
old report over a newer one.

## 9
verdict: broken
cue: defer-in-loop
A defer runs when the function returns, and this function returns before anyone has
read the track. cancel ends the context, the context belongs to the request, and the
body stops with "context canceled" somewhere in the file.

Returning resp.Body for the caller to close is fine as such. The two sensible looking
lines at the top spoil it, and go vet complains if you leave the cancel out. With a short track the data has
often arrived already and everything seems to work, so the first report says that
long trips sometimes have no line. If the function read the whole body itself, the
defer would be right. Otherwise the limit belongs to the caller, or in the timeout
of the client.

## 10
verdict: broken
cue: untrusted-input
The text goes into the address as it is. "Lock&Quay" asks for stations near "Lock",
because & starts the next parameter. "Mill Lane" makes a request line that the
server refuses with 400, because of the space. Most street names have a space.

It works for "Harbour", and that is what people type when they try it. Anyone can
also add a parameter of their own, such as &limit=100000. url.QueryEscape around
typed solves it, and so does building the query with url.Values and Encode. The
line would be fine with a value that cannot contain such characters, for example a
station number that was read with strconv.Atoi.
