# Predict before you run

Read the header and the code, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps your first
answers, so you can compare them with ours at the end.

## How can the bar go from 40 to 38, although the count itself never goes down? Tell it as a story of two files.

File A is ready and makes the count 38. Before A gets to draw, B and C are ready, make it 39 and 40, and draw. Then A
goes on and draws its 38. Each count was right when it was made. It was old when it was drawn.

The count goes up in one step, and nothing can come between. But counting and drawing are two steps, and between them
there is room for everybody else.

## Three complaints are in the ticket and the header: back, stuck at 49, never full. Which line of the code makes which one?

Back: go show(...) starts a new goroutine for each number, and nobody knows which one draws first. Without the go it is rarer
and still there. Stuck at 49: LoadAll waits for the files, not for these goroutines, so the last number may be drawn after
the end or never. Never full: a file with an error is not counted.

## Is it enough to make the count safe? Why not?

No. The count was never wrong: atomic.Int64 makes it safe, and the bar jumps all the same. What has to stay together is
the counting and the drawing. One way is one lock, held from the counting to the end of the drawing. Another one is a single
goroutine that draws, and hears from the others.

You often read that one should not call a foreign function under a lock, and it is good advice. A show that needs the
same lock would wait for ever. Here show cannot reach it, because the lock is a variable inside LoadAll. A slow show
still holds up everybody at the lock, but those are only files that are ready: the loading comes before it.

The lock has a price. Every number is drawn, one after the other. If a drawing takes 50 ms, 50 files that are ready
together need 2.5 seconds for a bar that nobody can follow. Whoever draws the newest count each time, and leaves out
the ones in between, is done after two drawings. The header allows both.

## Ready? Write yes below once your answers are final.

yes
