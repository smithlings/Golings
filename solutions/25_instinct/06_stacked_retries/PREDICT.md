# Predict before you run

Read client.go and service.go, then write your answer under each question
and save. The runner does not run the tests until every question has an
answer.

## How many requests does a dead backend get when a cart with one item is totalled?

9. Cart tries 3 times, and each time Client.Price sends up to 3 requests.
Retries in two layers multiply.

## How long does the user wait before seeing the error?

2.9 seconds, if the backend refuses at once. Client.Price waits 100ms and then
200ms, so its three calls wait 900ms together. Cart waits 1 second between its
tries, twice. A backend that answers slowly makes it even longer.

## Ready? Write yes below once your answers are final.
yes
