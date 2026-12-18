# Predict before you cut

Read export.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with where the bug turned out
to be.

## Which function do you think holds the bug, and why?

batch, because the symptom is about batches. dedupe was the other suspect:
it filters in place and shares the backing array of orders.

## What will you delete first, and what do you expect to happen?

Parsing and validation, by passing the lines straight to batch. They only
decide which IDs get through, so the bug should survive.

## Ready? Write yes below once your answers are final.
yes
