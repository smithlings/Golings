# Channels

In chapter 12, goroutines shared a variable and took turns. With a channel, one goroutine
gives a value to another. Both ways are normal Go, and many programs use both.

## The picture to keep in mind

What a send and a receive do depends on the state of the channel. For exercise 01 you need only
the first row. Closing comes in exercise 02 and buffers in exercise 04.

| The channel is | `ch <- v` | `v, ok := <-ch` |
| --- | --- | --- |
| unbuffered, from `make(chan T)` | waits for a receiver | waits for a sender |
| buffered, from `make(chan T, 3)` | waits only while 3 values are in it | waits only while it is empty |
| closed | panics | does not wait: first the values that are left, then the zero value and `ok` is false |
| nil, never made | waits for ever | waits for ever |

`close` on a channel that is closed or nil panics.

Most mistakes in this chapter are in the word "waits". For each send, ask who receives it,
also on the day when that one has given up and gone. For each receive, ask who sends or
closes.

A channel carries an order as well as a value. Everything that the sender wrote before the
send is visible to the receiver after the receive. Closing works in the same way for a
receiver that finds the channel closed. `15_seen_or_not` asks how far that goes. On an unbuffered
channel it also works the other way round: after the send, the sender sees what the receiver
wrote before it received.

## What to read, and when

- After 04: what exactly happens when a channel is full, closed or nil? The language
  specification has a few lines on each: [send](https://go.dev/ref/spec#Send_statements),
  then "Receive operator" and "Close".
- After 07: how do I connect several steps, and how do they all stop when one gives up?
  [Pipelines and cancellation](https://go.dev/blog/pipelines), an article from 2014 that
  still holds. It writes `wg.Add` and `wg.Done` where you now write `wg.Go`, and closes a
  channel `done` where you now cancel a context.
- After 16: why does my program not get faster with more goroutines or processors?
  [An answer in the Go FAQ](https://go.dev/doc/faq#parallel_slow).
- At the end: [How Go runs your code](../../guides/how-go-runs-your-code.md), for the
  question why all this works. It takes one question at a time, with a small program for
  each.
