# Key

## a
cost: 1 minute
The two lines have the same shape. Goroutines: 40 on Monday morning, 210,000 on
Friday evening, never falling, not even at night. Memory climbs with them, at
roughly 9 KB for each goroutine.

## b
cost: 1 hour
Nothing. About 105,000 lines, all of them "price served", at the usual rate each day. The
service does not know that anything is wrong, so it has nothing to log.

## c
cost: two and a half weeks
It lasts for eighteen days instead of five. The line climbs at the same speed as
before. You have learned that memory is not falling, which the message already
said, and two and a half weeks have gone by.

## d
cost: 5 minutes, plus an hour of waiting
One group is far larger than the rest, and it grew by 2,400 in the hour. That is
two for each of the 1,200 requests:

    209,344 @ 0x43e1 0x40b7 0x40a2 0x7c51
    #  0x7c50  price.(*Service).ask.func1+0x90  /app/price/ask.go:31

    30:  go func() {
    31:      out <- s.fetch(supplier)
    32:  }()

The same profile with debug=2 gives the state of each one: [chan send].

## e
cost: half a day
You find it, after about three hours, in ask.go. On the way there you also note
five other things that look suspicious and have nothing to do with this.

## cause 1
verdict: wrong
A cache is one object that gets larger. It would push the memory up and leave the
number of goroutines alone. Which check shows both numbers side by side?

## cause 2
verdict: right
Three goroutines send their price on an unbuffered channel and the handler
receives once. The other two stay in the send for good, and each keeps its stack
and the supplier's response alive.

A buffered channel with room for all three lets each of them finish, and so does a
select on the send and ctx.Done(). In a real service the profile is messier: the
group is split over several lines, and healthy goroutines that wait for the
network can look alike. That is why you compare two profiles instead of reading
one.

## cause 3
verdict: wrong
A good guess after the graphs, since a goroutine stuck in a call climbs in the same
way, and then a timeout would be the fix. Such a goroutine is in [IO wait] below
net/http. One that waits to hand over its price is in [chan send]. Which check
shows what each goroutine is waiting for?

## cause 4
verdict: wrong
The garbage collector frees what nothing refers to. A goroutine that is still
waiting is in use as far as it can tell, together with everything it holds. Running
it more often would only cost time.

## order
moves: a, d
cue: goroutine-exit
Memory that grows and never falls is held by something. The cheapest question is
whether goroutines hold it, and a graph answers that in a minute: if the goroutine
line were flat, a heap profile would be the next move and not this one. Once the
count climbs, two causes are left, a stuck call and a stuck send, and the
goroutine profile tells them apart and names the line. Go 1.27 also has a
goroutineleak profile, which lists only goroutines that can never wake up. Reading all the code also
finds it, at fifty times the price, and more memory buys time without telling
you anything.
