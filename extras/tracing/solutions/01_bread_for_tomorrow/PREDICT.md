# Predict before you run

Read bread.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Last night the orders of one shop could not be read. In the morning somebody looks at the spans of the night. Which of the spans of this call are there?

Only "read orders". Plan returns early, and its own span never ends. A span is handed on when it
ends, so "plan bread" is missing. The good nights are all there. In the bad ones, which somebody
wants to look at, a span is missing.

## Would this person find the call by looking for spans with an error?

No. RecordError adds an event with the text and leaves the status as it is. "read orders" counts as a
span without an error. SetStatus is a call of its own. The span of Plan needs it too, because a
failure of a child does not travel up by itself.

## Ready? Write yes below once your answers are final.

yes
