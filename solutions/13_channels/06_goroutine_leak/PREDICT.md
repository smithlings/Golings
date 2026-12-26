# Predict before you run

Read fastest.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## us answers first, with an error. eu has the file 60 ms later. What does Fastest return?

An empty string and the error from us. Fastest takes the reply that comes
first and does not look at whether it is an error. So a broken mirror that
answers quickly beats a good one.

## How many goroutines are still running after it returns, and when do they finish?

One for each other mirror, and they never finish. Nobody cancels them, so each
one first completes its download. Then it wants to send the reply, but the
channel has no buffer and nobody receives from it any more. It waits there
until the program ends.

## Ready? Write yes below once your answers are final.
yes
