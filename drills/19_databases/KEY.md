# Key

## 1
verdict: broken
cue: query-per-item
The loop calls a small helper, and the helper asks the database. 3,000 orders are 3,000
queries, and at 2 ms each that is six seconds. The query is fast, and there are too many
of them.

Lines alone shows no query, and line alone shows no loop. Each looks fine when you read
it by itself. A context in the arguments of a helper is a hint that it goes somewhere.
Get the names together with the orders, with a JOIN, or collect the ids and fetch the
customers in one query. In real code it works for years with a hundred orders, and gets
slower every spring. Counting the queries of one page view finds it faster than reading.

## 2
verdict: broken
cue: goroutine-exit
break leaves the select and not the for loop around it. The loop goes on. Since stop is
closed, receiving from it works at once every time, and the goroutine runs round in
circles and keeps a processor busy. If a temperature still arrives, it is saved too.

You can see that somebody thought about the end, and the case is there. In Go, break
belongs to the innermost for, switch or select. Write return. If something has to happen
after the loop, give the loop a label and break to that. In real code this shows up as a
server with one busy processor more after each week, and a restart helps for a while.

## 3
verdict: fine
cue: query-per-item
There is a query inside a loop, and the loop runs four times. It will run four times
next year too, whatever the shop sells. Four queries of 5 ms are 20 ms.

One query for all four seasons would save 15 ms, and somebody would have to sort its
rows into the pages afterwards. That can be worth it on a page that is opened all the
time, and it is no mistake to leave it out. In real code nobody notices the 15 ms, and
the simple loop is easier to change.

## 4
verdict: broken
cue: query-per-item
The 5,000 goroutines start at once, and then they stand in a queue for ten connections.
Ten queries at a time, 20 ms each, make 500 rounds, and that is ten seconds. In the
meantime every other page of the shop waits for a connection as well.

Without goroutines it would be 100 seconds, so this looks like a success. It hides the
question of why there are 5,000 queries. One query that returns all ids with their
prices needs one connection and usually a few milliseconds more than a single price. In
real code, first ask for less, and only then ask at the same time. The goroutines
themselves are written well: each has its own index.

## 5
verdict: broken
cue: query-per-item
3,000 times 10 ms is 30 seconds, and the proxy has given up after ten. The office sees
an error. If ctx ends with the request, about a third of the catalogue is stored. If
not, the import goes on and nobody is told.

People look for this pattern when they read, and it is just as slow when they write.
Most of the 10 ms is waiting for the disk at the end of each transaction. Put the whole
loop into one transaction, and there is one such wait at the end. It also means that the
catalogue is stored completely or not at all. In real code the first test file has
twenty lines, and the import seems to be instant.

## 6
verdict: fine
cue: query-per-item
Each part of 500 ids is one query. For 20,000 ids that is 40 queries and a little over a
second. The night has a minute for it.

The number of queries does grow with the data here, but 500 times more slowly than the
list. With ten times as many kinds of seed, it would still take only 12 seconds. The
parts are needed because the query takes a limited number of ids, and many databases
have such a limit. In real code this is the usual middle way between one query for each
item and one that is too large.

## 7
verdict: broken
cue: unsynchronised-sharing
Any number of goroutines can hold RLock together, and this method also writes to the
map. Two visitors can write at the same moment, and then the program may stop with
"concurrent map writes", or a reader sees the map in the middle of a change.

There is a lock, it is released with defer, and the map is never touched without it. All
that is right except for the kind of lock. The write needs Lock. Holding Lock during
shrink would make everybody wait for a second, so shrink the picture without a lock, and
take Lock only for the assignment. In real code this usually begins as a method that
only reads, and the cache is added later.

## 8
verdict: fine
cue: repeated-effect
Sending a statement again without knowing what became of the first one is a good reason
to stop. So ask what the second one does if the first did arrive. It sets the same
number again, and nothing is different.

The statement stores a result and not a change. With `bags = bags - ?` a lost answer
would take the bags off twice. It also matters that nobody sells in the evening:
otherwise the second try could wipe out a sale made in between. If all three tries fail,
the caller gets the error and can say so. In real code there is usually a short pause
between the tries, and an end when ctx is over.

## 9
verdict: depends
cue: check-then-act
The fact that flips it is whether anything else can change the same row between the two
statements. With one till that finishes a sale before it begins the next, nothing can,
and the number is right. With two tills, both can read 10, and both write their own
result. Five bags and three bags are gone, and the database says 7 or 5 in place of 2.

The text speaks of the person at the till, and that does not say how many tills there
are, or whether the website sells from the same shelf. So ask that. In real code
the answer often changes later, when a second till is bought and nobody thinks of this
function. One statement does it all: `SET bags = bags - ? WHERE id = ? AND bags >= ?`.
