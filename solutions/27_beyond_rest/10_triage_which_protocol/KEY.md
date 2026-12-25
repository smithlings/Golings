# Key

## 1
verdict: broken
cue: breaking-change
From tonight, 300 shops get a connection error instead of JSON. grpc.NewServer speaks
gRPC over HTTP/2 and nothing else, and a page in a browser cannot speak that without
a translator in between.

What gave it away is who sits at the other end: programs that you cannot change, in
browsers. That is the home ground of plain HTTP with JSON. If all callers were servers of
the same company, the move could be right, with both versions running side by side
until the last caller has moved. In real life the plan says "faster" and does not
mention the callers, so ask for the list of them.

## 2
verdict: broken
cue: query-per-item
One request for the works and 40 for the artists, one after the other: 41 times 0.2
seconds is more than 8.

Your colleague has a point. This is the problem that GraphQL was made for: the app
writes down everything the screen needs, and one request brings it. But it is not the
only way out. When there is only this app and one team, `GET /works` can give the
names of the artists too. GraphQL pays when several apps, each with its own screens, ask
one server for different things. Sending the 40 requests at the same time would help
here, and is still 40 requests. On the developer's own machine, all of this takes a few
milliseconds, which is why it gets so far.

## 3
verdict: fine
cue: state-in-one-process
A change is at most one minute away from each copy. The proxy keeps an answer for four
minutes, and a browser for four more, if the proxy does not say how old the answer
already is. Nine is less than ten.

This is the case where plain REST wins without a fight. Everybody gets the same
answer to the same GET, so the proxy and the browsers can keep it, and most visitors
never reach the server. The same data over gRPC, or as a GraphQL query in a POST, would
pass by those caches. The variable in each copy looks suspicious, but it is only a cache
that fills itself again. It would be wrong if a visitor could change the hours through
one copy and had to see the change at once.

## 4
verdict: broken
cue: repeated-effect
When the printer needs a minute, the answer comes too late. The service sends the same
payment again, and the order gets a second ticket, and a third.

A call from another company to your server is a webhook. Its sender cannot know
whether a late answer means "done" or "lost", so it repeats, and every receiver has to
expect that. Even a fast answer can get lost on the way. The usual shape is short:
save the number of the payment with a UNIQUE rule, answer 204, and print afterwards from
what was saved. If printing twice did no harm, as with setting an order to "paid",
only the wait would be left to criticise.

## 5
verdict: fine
cue: goroutine-exit
Both directions work: up with a POST, down with server-sent events. The handler sends
each message at once and returns when the page leaves, also when nobody writes.

The colleague's sentence sounds right and is a rule of thumb at best. A WebSocket pays
off when a page sends many small things a second, as in a game or a shared drawing. Then
one request for each is too much. It costs a library, and code for connecting again,
which EventSource has built in. The events here have no id, and that would lose
messages if the page did not load the last 50 each time it connects. One limit to know:
over HTTP/1.1 a browser opens about six connections to a site, for all its tabs.

## 6
verdict: fine
cue: unbounded-wait
The call itself shows no time limit, and it has one. http.TimeoutHandler gives the
request a ctx that ends after 2 seconds. The call takes that ctx, so the page is
answered in time. gRPC also sends the limit along, so the depot can stop working on an
answer that nobody waits for.

Between two services of one team gRPC is at home: both sides are built from one
contract, no browser is involved, and nobody outside has to be asked when it changes.
JSON over HTTP would work as well. With context.Background() in place of r.Context(),
the page would still get its answer after 2 seconds, and each hanging call would stay
behind.

## 7
verdict: broken
cue: state-in-one-process
The request is over, so Shutdown does not wait for the goroutine. When the program ends
in those 20 seconds, the invoice is never sent, and nothing remembers it. When the
mail server is down for two minutes, there is only a line in the log.

Work that must happen has to be written down somewhere that outlives the
program. That is what a queue is: a message stays there until somebody has done it
and says so. A table in the database that you already have is often enough: save the
order and the open invoice in one transaction, and let a loop send what is open. If
the work were only nice to have, such as filling a cache, this goroutine with its time
limit would be fine.

## 8
verdict: broken
cue: untrusted-input
An author has books, a book has authors, and those have books again. The client decides
how far that goes. With ten books for each author and two authors for each book, a query
of about 80 bytes with three rounds leads to more than 4,000 questions, and each further
round to twenty times as many.

The limit on the length looks like care and does not touch the problem. What costs here
is the depth. In this library, graphql.MaxDepth(6) as a third argument refuses such a
query before it runs. That is a beginning: a client can still ask for one list many
times under other names, so a real limit counts the questions too. The freedom to ask
for anything is what a client likes about GraphQL, and with strangers it needs a price.
If only your own app sent queries, you could also accept only the ones it really has.
And your colleague has a point: a REST address for each page has its cost built in.

## 9
verdict: broken
cue: zero-or-absent
Until the end of the month, most shops still have a server that has never heard of field 5.
It fills only price. The till gets no error, reads price_cents as 0, and gives the bread
away.

A new client with an old server is the half that people forget. The contract itself was
changed correctly, with a new number for the new field, and that only promises that both
sides can read each other. What a missing field means is up to your code. Here the till
has to fall back on price, or the servers have to go first. With the word optional in
front of the field, the till could at least tell "not sent" from "costs nothing". Your
colleague's rule is a good one for sums, and nothing is added up here: the number is
only printed, with two digits.

## 10
verdict: fine
cue: repeated-effect
Twelve desks with one small GET every 30 seconds are less than one request in two
seconds. The server does not notice them.

Asking again and again is called polling, and it has a bad name that it does not
deserve here. It needs no open connections, it survives a restart of the server without
a line of code, and a failed attempt is followed by the next. That is safe
because the GET changes nothing. A stream would pay off if the news had to arrive within a
second, or if there were 50,000 desks that ask and nearly always hear "not yet". If the
loop repeated a POST that starts a report, each round would do harm.
