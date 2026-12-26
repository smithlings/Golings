# Predict before you run

Read backup.go, then write your answer under each question and save. The runner does not run
the tests until every question has an answer. It keeps your first answers, so you can compare
them with ours at the end.

run is the function of the goroutine that copies the files. Each question is about one read: is
the reader sure to see what the other goroutine wrote? Say what makes it sure, or what is
missing.

## run reads b.disk, which Start wrote.

Sure. Start writes disk before the go statement, and a new goroutine sees everything that was
written before the line that started it.

## Current reads b.current, which run writes.

Not sure. Nothing makes an order between the two. The screen may show an older file, and Go does
not promise that it ever sees a newer one. It can also get half of one name and the length of
another, because a string has two parts. A lock on both sides repairs it, or an atomic.Pointer.

TestCurrent finds nothing here, even with -race. The test itself sends the answer through a
channel and starts a goroutine for each question, and that makes an order by accident. In the
office nobody does that. TestScreen asks without any signal, and there the detector sees it.

## Summary reads b.copied after <-b.done, and run wrote it.

Sure, although copied is a plain int without a lock. run writes it before the close, and a
receive that finds the channel closed comes after the close. After that nobody writes it.

## Summary reads b.free after <-b.done, and run wrote it.

Not sure. The line looks like the one before, but run writes free after the close. A signal
carries only what was written before it. So Summary waits, and still comes too early if the disk
needs a moment.

We ran the first version 300 times without -race, on a busy computer and without the test with
the slow disk. It passed 298 times. Twice the line said "0 GB free".

A lock around free, or an atomic, makes the race detector quiet, and the number can still be 0.
Every access is then safe, and Summary is still allowed to be first. The repair is to close the
channel when all is written, in the last line of run.

## Problem reads b.problem, a plain string, and run wrote it.

Sure. run writes the text first and stores true in failed afterwards. If Load returns that true,
then everything written before the Store is visible too, the text as well. So an atomic does more
than keep a number in one piece: it is a signal like the others.

It holds because nobody writes problem after the Store, and because Problem looks at failed
first. If you put the two lines in run the other way round, it is gone.

You could also put one lock around everything. That is right if the close comes last, and here it
costs nothing that anybody would notice. But then the code no longer says which reads were in
danger. If you locked everything before you had an answer to these five questions, look at them
once more.

## Ready? Write yes below once your answers are final.
yes
