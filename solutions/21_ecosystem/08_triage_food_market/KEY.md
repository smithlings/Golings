# Key

## 1
verdict: fine
cue: goroutine-exit
A plain errgroup.Group has no context of its own, so an error cancels nothing. All mails go
out, Wait waits for every one of them and then returns the first error, with the name of the
stall in it.

You have seen errgroup.WithContext so often that the short form looks like something was
forgotten. With it, the wrong address of the baker would cancel the ctx of all the others,
and the mails that were still on their way would fail. Use WithContext when the results are
worth nothing without all parts, and the plain group when each part counts for itself. If the
log should name every stall that failed, collect the errors and use errors.Join. In real
code this is the difference between one missing mail and sixty.

## 2
verdict: depends
cue: zero-or-absent
The fact that flips it is whether the app can show a stall whose offers are null. A stall
with a nil slice is sent as "offers":null, and one with an empty slice as "offers":[]. With
EquateEmpty the test takes both for the same, so it is green for either.

If the app treats null like an empty list, this is just the right option, and the test does
not fuss about something nobody sees. If the app stops at null, it lets the one mistake
through that it is there for. An option for cmp says which differences do not count. Ask
whom they do not count for: Go code that ranges over the slice sees no difference, a program
in another language may. In a real project compare the JSON text when a different program
reads it.

## 3
verdict: broken
cue: state-in-one-process
The limiter is made inside the handler, so every request gets a new one. A new limiter has
one token and lets its first caller through at once, and there is never a second caller. A
hundred customers become a hundred questions in the same moment, and the market is blocked
for an hour.

Each line for itself is right, also the numbers. The mistake is how long the limiter lives.
Something that counts has to be shared by everybody it counts, so it belongs in the Market,
next to streets, and is made once. No test with a single request can see this. In real code
the same happens to caches, to locks and to an http.Client that is made for each call.

## 4
verdict: fine
cue: map-order
Allergens collects its result from a map, so the order changes from one call to the next. The
text says that nobody cares about the order, and ElementsMatch does not look at it. The keys
of a map are there only once, and a second "milk" would make the test fail.

A slice from a map in a test should make you look twice, because assert.Equal would be red
every other run. The test asks for just what the text asks for. If the app showed the pictures
in this order, they would jump around at each visit, and then the function should sort and
the test should compare with Equal. In real tests, sort only what somebody reads in order.

## 5
verdict: broken
cue: unbounded-wait
The prices are still loading when SetLimit runs, and that is what the documentation forbids. A
function that starts under a limit takes a place and gives it back at the end. The one for the
prices has started without a limit, so it took no place, but at its end it gives one back. One
photo is then left over and waits forever to give back its own, and Wait never returns.

If the prices happen to be there before SetLimit runs, everything works, so on your computer
it probably does. The comment makes the order look planned. Set the limit right after the
group is made, or use two groups. In real code, read the one sentence with "must" in the
documentation of a method. There is rarely more than one.

## 6
verdict: depends
cue: state-in-one-process
The fact that flips it is how many copies of this program run at the same time. The limiter
lives in the memory of one program. A single copy never sends more than five messages a
second. Two copies on two servers have a limiter each and send up to ten, and the company
throws half of them away.

Inside the program everything is right: one limiter, made once, shared by all. That is why
you have to look outside. The limit belongs to the market and not to a program. With two
servers you can give each of them half, or let one place send all messages, for example from a
queue in the database. In a real system also think of the moment when a new version starts
while the old one is still running.

## 7
verdict: broken
cue: captured-variable
NewBot runs once, so there is one variable urgent for all messages. cobra writes to it when it
sees --urgent, and does not set it back to false for the next message. After the first urgent
order, every order comes by taxi, until somebody restarts the program.

In a command that runs once and ends, this is never a problem, and all examples in the
documentation of cobra are like that. Here the same tree is executed again and again. Build
a new tree for each message, as the tests in this chapter do with NewRootCmd. In real
programs you find this when tests share one tree of commands: each test is green alone, and
together they depend on their order.

## 8
verdict: fine
cue: unbounded-wait
Allow takes a token or says no, and never waits. The first twenty searches get theirs, and the
others hear at once that they should try again. All requests share one limiter, because it
is a field of the Market and is made when the program starts.

After Wait in so many examples, Allow can look like the careless version. With Wait, the
visitors would queue up, and each of them would hold a connection for longer and longer. Wait
is for work that has to be done, Allow for a visitor who can press the button again. If the
market starts a second server, each one still protects itself, and that is all the text asks
for. In real code the answer is status 429, so that programs can also understand it.

## 9
verdict: broken
cue: unbounded-wait
A visit starts the visits of its smaller groups, and keeps its own place until all of them
have started. When four visits are at that point, all four places are taken by functions
that wait for a free place. Nobody returns, so none becomes free, and CountOffers hangs.

With few groups there is always one visit without smaller groups that returns and makes room.
So the tests pass, and the shop hangs when the market has grown. Waiting for a place while
you hold one is the mistake. You can let visits only collect the names of the next groups
and start those from outside, one level after the other, or limit just the loading in m.page
and not the goroutines. In real code this turns up wherever tasks start tasks in a pool with
a fixed size.

## 10
verdict: broken
cue: goroutine-exit
When Place fails, require.NoError reports the error and calls t.FailNow, which ends the
goroutine that called it. That is the one that should send the order. The test itself is
waiting on the channel and hears nothing. It stands there until go test gives up, after ten
minutes unless you say otherwise.

While Place works the test is green, so you only find out on the day you need it. Send the
error along with the order, for example in a struct, and call require in the function of the
test. assert would not end the goroutine, but it would send an empty order, and you would get
one more failure that means nothing. In real tests, look for require and t.Fatal below every
go statement.
