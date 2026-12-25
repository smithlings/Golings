# Key

## a
cost: 60 pounds a month, and two weeks to be sure
In the first week nothing happens, and the owner thanks you. In the second week the
website is gone twice. It takes a little longer to go than before.

## b
cost: 3 hours
There are eleven handlers. Two of them you would write in another way. The one for the
prices compiles a regular expression for every visitor. The one for the posters reads
the whole file into memory before it saves it. Whether either of them has to do with the
website going away, the code does not say.

## c
cost: 30 minutes
Between 3 and 14 requests were open each time. The ones for prices and cards were a few
hundred bytes long. One request was there all five times, always from another address: a
POST to /posters that was still sending. The proxy had passed on between 1.7 and 1.9 GB
of it. The posters of a normal day have 5 to 80 MB.

## d
cost: 2 minutes
All five times the system ended the program because the memory of the server was used
up, and started it again. The hour before looks the same each time: about 90 MB, minute
after minute. In the last five minutes it goes up to 1.9 GB.

## e
cost: half a day
With 500 visitors at once the prices take 40 ms and the program uses 130 MB. On the
busiest day so far there were 25 at once.

## cause 1
verdict: wrong
A good guess after an advertisement. A crowd needs memory for each visitor, so there
would have to be hundreds of requests open at the same moment, also at four in the
morning. How many were open when the website went away?

## cause 2
verdict: wrong
A program that never gives memory back climbs like a staircase, for hours or days, and
it climbs faster when there are more visitors. After a restart it would be small again
and start over. What did the memory look like in the hours before?

## cause 3
verdict: wrong
A panic in a handler ends only that one request, because net/http catches it. A panic in
a goroutine that the handler has started does end the whole program. Its last words
would then be a stack trace, and the memory would have nothing to do with it. What does
the system say about the end of the program?

## cause 4
verdict: right
The handler for the posters calls io.ReadAll(r.Body). For a file of 80 MB that is
wasteful, and for one of several gigabytes there is no room. The program is ended, and
all other visitors lose their page too. Some people sent a film for the screen in the
window, and nobody had told them that it could not work.

http.MaxBytesReader stops at the size that you choose, and the visitor gets a 413 with a
sentence that helps. Below that size, io.Copy can write the file to the disk piece by
piece. A bigger server only moves the size at which it happens. In real programs the
limit is usually added on the day after such a file.

## order
moves: d, c
cue: untrusted-input
The owner has asked whether to buy something, and that is the slowest way to find out.
The system has already written down why the program ended. Two minutes tell you that the
memory ran out within five minutes. That rules out a slow climb and a panic. A crowd or
one huge request could both do it, and the log of the proxy shows which.

The proxy's log alone makes the large file a strong suspect. It does not show that the
memory ran out. Two minutes with the operating system do. Reading the code finds the
handler as well, next to another one that looks just as suspicious. The program's own
log would not help much here, because many programs write the line for a request only
when it is finished.
