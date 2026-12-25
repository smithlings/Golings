# Predict before you run

Read the ticket in relay.go and the code, then write your answer under each
question and save. The runner does not run the tests until every question
has an answer. It keeps your first answers, so you can compare them with
what the tests show.

## What do you think is wrong, and which earlier chapters does it come from?

Three things. Publish leaks goroutines, because it stops receiving after the
first failure (13_channels/06). For the same reason it reports only that one
failure (10_errors/07). And the requests do not use ctx, so a subscriber that
never answers holds its goroutine even after the caller has given up
(17_http_client/04).

## Where in the code?

In relay.go, the return err inside the last loop of Publish, together with
results := make(chan error), which has no buffer. In deliver.go,
http.NewRequest, which should be http.NewRequestWithContext.

## Ready? Write yes below once your answers are final.
yes
