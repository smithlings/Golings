# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## Draw keys and saves on a line of time. Which two rules do you see, and when does each clock start?

The pause: 2 seconds after a key, and each new key starts this clock again. The limit: 10 seconds, and it
starts with the first key that is not saved. No later key may touch it.

The clocks differ only in when they start. A save stops both.

## What is your first idea, and which author loses work with it?

A time.AfterFunc of 2 seconds that each key sets back. Whoever types without a pause never gets a
save. A second dead end is a save every 10 seconds, no matter what: it saves when nothing has
changed, and it waits 10 seconds although the author has long stopped.

## A save takes 5 seconds, and a key comes in the middle. What must happen, and what must not?

The key is not in the text that is being written, so it is not saved, and a new save has to follow. It
must not be marked as saved when the running one ends. The new save must not start before the old
one is done, or the older text may arrive last and win. And Type must not wait, or the letters
appear on the screen 5 seconds late.

## The author closes the window. In which states can the editor be at that moment?

Four, from two questions: is something not saved, and is a save running?

- Neither: return.
- Not saved: save now.
- A save is running: wait for it.
- Both: wait for it, then save the rest, and wait for that.

The same two questions decide everything else as well. That is why our solution has these two, one
place that starts a save, and one goroutine that knows them.

## Ready? Write yes below once your answers are final.
yes
