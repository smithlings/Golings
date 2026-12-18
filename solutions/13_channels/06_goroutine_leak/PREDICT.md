# Predict before you run

Read fastest.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Fastest is called with three mirrors. Does it return the right reply?

Yes. It returns the first reply that arrives, which is what it promises.
The bug does not show in the return value.

## How many goroutines are still running after it returns, and when do they finish?

Two. Each loser blocks on replies <- ... on an unbuffered channel nobody
reads again, so they never finish. They live until the process exits.

## Ready? Write yes below once your answers are final.
yes
