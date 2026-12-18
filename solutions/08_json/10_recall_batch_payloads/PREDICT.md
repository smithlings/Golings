# Predict before you run

Read payloads.go and payloads_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Append aliasing (chapter 05). Appending to a slice that has spare capacity
writes into the caller's array, so every payload shares the same last slot.

## Where in the code?

The append(shared, own[to]) call in Build. All payloads see the entry of the
recipient served last. slices.Clip(shared) forces a copy.

## Ready? Write yes below once your answers are final.
yes
