# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## How much do you have to know before you can give out the very first line?

The first line of every log. Any of them can be the earliest. More is not needed: each log is in
order, so what comes behind its first line is not earlier.

This stays true after each step. One line has been given out, so one line is missing, and only its
log has to be asked.

## What is your first idea, and what does it do with a program that never ends?

Read all logs into one slice and sort it. It is a good idea for logs that have ended and fit into
memory. Here Next never says io.EOF, so the sorting never starts.

Another dead end: compare log 1 with log 2, then log 3 with log 4. Each pair is right, and
the whole is not, because the earliest line may be in any pair.

## One program writes nothing for an hour. What can Merge do in this hour?

Nothing, as soon as it needs a line from that program. The line that comes in an hour may have been
stamped a second ago. Whoever gives out other lines meanwhile may have to put one in front of them
later. This is the price of the right order. A real tool would let the user choose, for example
"wait for at most five seconds", and then it sometimes shows a line too late.

## What is the smallest version that would be useful? How do you get from there to ten?

Two logs: keep one line of each, give out the earlier one, ask that log again. From there you
can go two ways. Keep a line for each of the ten and look for the earliest of them, as our
solution does. Or notice that two merged logs are a log again, with a Next of its own, and merge that with the third.
Both pass.

## Ready? Write yes below once your answers are final.
yes
