# Predict before you run

Read golines.go and its test, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

The order of the conditions around &&, from 02_decisions/02. The left side is
looked at first, and the right side only if the left one is true.

## Where in the code?

In the if of PatchRelease. It reads numbers[2] and then asks whether there are
more than two numbers. For "go 1.13" there are two, so it panics before it gets to
the question. With the length first, numbers[2] is only read when it is there.

## Ready? Write yes below once your answers are final.
yes
