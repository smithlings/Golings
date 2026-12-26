# Key

## a
cost: a week
Without the map it happens two or three times a day, all week long. The map is not the
cause, and you know nothing about what is. The guests had to do without the map for a
week.

## b
cost: 5 minutes, plus half a day until it happens
The site has been standing still for two minutes. There are 38 requests, and 37 of them
are in the same line:

    goroutine 9120 [sync.Mutex.Lock, 2 minutes]:
    site.(*Weather).Today    /app/site/weather.go:24

The other one has got past that line and is further down in the same function:

    goroutine 9107 [select, 2 minutes]:
    net/http.(*persistConn).roundTrip    (waits for an answer)
    site.(*Weather).Today    /app/site/weather.go:29

    24:  w.mu.Lock()
    25:  defer w.mu.Unlock()
    26:  if time.Since(w.fetched) < 10*time.Minute {
    27:      return w.text, nil
    28:  }
    29:  resp, err := w.client.Get(w.url)

## c
cost: half a day, plus a few days to see
The map opens faster, which the guests like. The site stands still as often as before,
two or three times a day, and you still do not know why.

## d
cost: 10 minutes
The release has 40 lines: one more entry in the menu and a page that sends a file from
the disk. You find nothing wrong in them.

## e
cost: 2 minutes
It began at 14:10:02. In the next four minutes 53 requests came in, for all kinds of
pages, and none of them ended before 14:14:06. Then all 53 ended within the same second.
Two of them were for the map. In the hour before, it was opened three times.

## cause 1
verdict: wrong
A full line makes every page slow, and the slowest are the biggest. The pages would end
one by one, each when its last byte is through, and many people would have to open the
map at about the same time. How often was it opened just before a standstill, and did
the pages end one by one?

## cause 2
verdict: right
The weather is kept for ten minutes. After that, the next request takes the lock and
asks the weather service for a new text, and it still has the lock while it does so. The
client has no timeout. When the service needs four minutes, every page on the site needs
four minutes, because all of them show the weather.

Give the client a timeout of a few seconds, and do not keep the lock during the call:
show the old text until the new one is there. The weather service moved to new machines
on Monday and has been slow at times since then. The map went online a day later.
In a real program the lock and the call are often in different functions, and neither
looks wrong alone.

## cause 3
verdict: wrong
Possible so far: requests that wait for a database connection can also end together. You
have not yet seen what they wait for. What are they all waiting for?

## cause 4
verdict: wrong
A map that is drawn again for each visitor costs processor time for each visitor. A
standstill of minutes would need a crowd in front of the map, and the goroutines would
be running or runnable, not parked. How many visitors opened the map, and what are the
goroutines doing?

## order
moves: b
cue: unbounded-wait
What the goroutines are doing settles all four causes at once. With a full line they would be
writing to the guests, with a busy processor they would be running, and without a free
connection they would wait in database/sql. Here 37 wait for the lock of the weather, and the
dump names the line. It takes half a day to come, because this can only be seen while it happens.

While you wait, the log is worth its two minutes. It shows that hardly anybody opened the
map and that all pages ended in the same second. That clears the map and the processor. A
lock and the database look the same from outside, so you need the goroutines all the same.

Reading Tuesday's release sounds sensible and cannot find it, because the fault has been
there since spring. Something outside the program changed. Taking the map out for a week
costs the most and answers only one question.
