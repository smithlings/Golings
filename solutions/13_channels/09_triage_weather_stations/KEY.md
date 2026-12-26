# Key

## 1
verdict: depends
cue: goroutine-exit
The fact that flips it is whether the caller reads until the result is closed. If it
does, each inner goroutine ends when its station's channel is closed in the evening,
Wait returns, and the last goroutine closes out. If it stops early, for example after
the first storm warning, the senders wait at out <- r for good, and there are more of
them every day.

The goroutine at the bottom looks forgotten, but it is needed. If Merge called
Wait itself, it would never return, because nobody could read from out yet. In real
code the reader that stops early is often added a year later, so many versions of this
function take a context too.

## 2
verdict: broken
cue: zero-or-absent
A receive from a closed channel does not wait. It returns the zero value at once,
every time. From the evening on, the loop saves 0 degrees as fast as it can, and in
the mountains 0 looks like a real temperature.

for celsius := range readings would end by itself, but a select has no such rule. It
needs celsius, ok := <-readings and a return when ok is false. If the driver never
closed the channel, this code would be right. In real programs the first thing
people notice is one processor at 100%, and the zeros in the table turn up much
later.

## 3
verdict: broken
cue: goroutine-exit
Each goroutine waits at its send until somebody receives. After the first error Average
returns and nobody receives any more. With 40 stations up to 39 goroutines stay behind,
every minute in which one station fails.

The good path hides it: without an error every answer is received and nothing is left
over. Look at each return in the receiving loop and ask who is still sending. Without
the early return the code would be fine. In a real program this shows as memory that
grows in winter and not in summer.

## 4
verdict: fine
cue: unclosed-resource
Every turn of the loop makes a new timer, so a reading starts the ten minutes again.
After an alarm the next turn waits ten more. That is what the text asks for.

You may have learned that time.After in a loop leaks, because a timer stayed in memory
until it fired. Since Go 1.23 the garbage collector takes a timer that nobody can reach
any more, whether it has fired or not. In a program built with an older version you
would use one timer and Reset it.

## 5
verdict: broken
cue: unclosed-resource
The slot is given back in the last line, and the return above it skips that line. Each
failed photo costs one slot. After the fourth failure in one round the loop waits at
slots <- struct{}{} for ever, and FetchPhotos never returns.

A slot in a channel is something you open and close, like a file. defer func() {
<-slots }() as the first line covers every path. With no more than three failures in a
round nobody notices, since the channel is new in each round. In real code the early
return is usually added later, by someone who looks at the error and not at the end of
the function.

## 6
verdict: depends
cue: unbounded-wait
The fact that flips it is whether the context of the page has a deadline of two seconds
or less. With one, both selects give up in time and the page can say "no answer". With
a context that is only cancelled when the visitor leaves, Ask waits as long as the
visitor does.

Nothing is wrong inside Ask. It has two waits and both listen to ctx. A limit can sit
here or in the caller, and a function that takes a context leaves that to the caller.
When you review one, look at the place that makes the context. In real code there are
often several callers, and one of them passes context.Background(), a
context that never ends.

## 7
verdict: fine
cue: unbounded-wait
A bare receive has no way out of its own, so you have to ask what ends the other side.
Here it is send, which returns when its context is done, and that context ends after
five seconds. The send on north always meets the receive in the last line.

The channel needs no buffer, because Restart has no return between the go statement and
the receive. An early return if the south mast fails would change that, and it would
leave the goroutine behind. The whole answer rests on the promise about send. A send
that ignores its context would hang here, and in real code you should check that before
you trust it.

## 8
verdict: broken
cue: defer-in-loop
defer runs when the function returns, not at the end of a turn of the loop. Archive
returns when the program ends, so each reading leaves one more open file. Sooner or
later the program reaches the limit for open files. OpenFile then fails with "too many
open files" and the archive stops.

With ten readings and a closed channel, as in a test, all is well. Close the file at the
end of each turn, or put the body into its own function, where the defer belongs to one
reading. A loop over a handful of files could keep the defer. In real programs the
error often appears somewhere else first, for example when the web server cannot accept
a visitor.

## 9
verdict: fine
cue: goroutine-exit
The channel has room for one answer from every station. A send into free room does not
wait, so each goroutine finishes, also when StrongestWind has returned long ago. The
channel and the answers in it are then collected, and nobody has to close it.

Everything hangs on the second argument of make. Without it, one early error would leave
up to 39 goroutines behind that wait to send, and somebody who tidies up may well remove
it. The answer flips if a goroutine sends more than once, or if the size is a fixed
number and a station is added. Starting at 0 is safe because a wind speed is never
negative.

## 10
verdict: fine
cue: unbounded-wait
The timer is made once, before the loop. It runs on while answers come in, so ten
seconds after the start limit is ready and Collect returns what it has. If all 40
answer sooner, the loop ends by itself.

A loop that waits for answers which may never come is worth a second look. Ask what the
timeout limits: the whole wait, or the gap between two answers. With time.After inside
the select, each answer would start a new ten seconds. Answers that drip in every nine
seconds would then keep Collect busy for minutes, and the radio would transmit without
it. In real code the two versions look alike in a test where all the answers come at
once.
