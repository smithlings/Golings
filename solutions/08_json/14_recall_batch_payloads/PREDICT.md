# Predict before you run

Read payloads.go and payloads_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Append aliasing, from 05_slices/03: two appends to one slice can write into
the same array.

## Where in the code?

The call append(shared, own[to]) in Build. When shared has spare capacity,
every recipient's own entry goes into the same place behind it. So all
payloads end with the entry of the last recipient. slices.Clip(shared) removes
the spare capacity, and then each append makes a new array.

## Ready? Write yes below once your answers are final.
yes
