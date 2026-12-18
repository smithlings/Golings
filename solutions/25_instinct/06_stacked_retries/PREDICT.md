# Predict before you run

Read client.go and service.go, then write your answer under each question
and save. The runner does not run the tests until every question has an
answer.

## How many requests does a dead backend get when a cart with one item is totalled?

9: Cart tries 3 times and each try is a Client.Price that tries 3 times.

## How long does the user wait before seeing the error?

2.9s. Each Client.Price waits 100ms + 200ms = 300ms, three of them make
900ms, and Cart adds two waits of 1s between them.

## Ready? Write yes below once your answers are final.
yes
