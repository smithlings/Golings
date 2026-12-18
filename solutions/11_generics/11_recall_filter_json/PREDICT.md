# Predict before you run

Read filter.go and filter_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Nil versus empty slices (chapter 05). A nil slice encodes as JSON null,
an empty one as [].

## Where in the code?

The var out []T line in Filter. When nothing matches, out stays nil.
Map already makes its slice, which is why it behaves.

## Ready? Write yes below once your answers are final.
yes
