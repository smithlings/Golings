# First move: a website that comes back by itself

A message from the owner of a print shop:

> Two or three times a week our website is gone. After ten seconds it is back without
> anybody doing anything. It has happened at noon, in the evening and once at four in
> the morning. Since our advertisement in the paper we have twice as many visitors, and
> our server is the smallest one you can rent, with 2 GB of memory. A bigger one costs 60
> pounds a month. People look at our prices, order cards and send us the files for their
> posters. Shall I order the bigger server today?

You can run any of these checks. They do not cost the same, and one check can
decide what the next one is worth.

Checks:

a. Order the bigger server and see whether it still happens. (60 pounds a month, and two weeks to be sure)
b. Read the code of all the handlers. (3 hours)
c. Find out from the log of the proxy, which stands in front of the program, which requests were open each time. (30 minutes)
d. Ask the operating system why the program ended the last five times, and how much memory it had used in the hour before. (2 minutes)
e. Send 500 visitors at once to a copy of the website. (half a day)

Causes:

1. More visitors at the same moment than the server can serve.
2. Memory that is never given back, so that the program grows from day to day.
3. A mistake in the program that ends it, such as a nil pointer in a goroutine.
4. One request that is far bigger than anybody has planned for.

Before each move, write what you expect to see. Then write the letter of one check,
and the runner shows what it returns. Take as many moves as you need, and name the
cause when you are sure.

## Move 1

Expect: if it is the visitors, the memory climbs slowly to a peak
Check: d

## Move 2

Expect: many open requests, or a single strange one
Check: c

## Move 3

Expect:
Check:

## Move 4

Expect:
Check:

## Move 5

Expect:
Check:

## Cause

Cause: 4

## Next time
