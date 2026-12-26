# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## Patience is 2 seconds, and spare needs 1 second. Draw a time line for each: main never answers; main fails after 0.1 seconds; main has the tour after 2.5 seconds. When does Load return?

Main never answers: spare is asked at 2.0, and Load returns at 3.0.

Main fails after 0.1: spare is asked at 0.1, and Load returns at 1.1. There is no reason to
wait for the end of patience, because nothing more can come from main.

Main has the tour after 2.5: spare is asked at 2.0, and Load returns at 2.5 with the tour
from main. The end of patience was a reason to ask somebody else. It was no reason to
stop listening to the first one.

## What is still running when Load returns, in each of the three?

In the first one the request to main, in the third the one to spare, and in the second
nothing. What is still running has to hear that nobody needs it, through a ctx that Load
cancels (13_channels/05). And its goroutine has to be able to deliver its answer or drop it,
or it waits for ever (13_channels/06).

## What is the smallest version that would be useful? Which of the three time lines does it get wrong?

Give main a ctx that ends after 2 seconds, and ask spare if there was an error
(17_http_client/04). These are five lines without a goroutine, and the first two time lines
are right. Many programs do no more than that.

The third is wrong: main was half a second away from its answer, and Load threw that away and
began again. On a morning when main needs 2.5 seconds for everybody, all guides ask spare,
and nobody hears main any more.

Asking both at once gets all three times right, or better. It is wrong on the days
when all is well: then the small machine gets every request.

What works is one place that waits for three things: an answer, the end of patience and the end
of ctx. Whatever happens first decides what comes next.

## Ready? Write yes below once your answers are final.
yes
