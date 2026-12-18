# Predict before you run

Read passrate.go and passrate_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Integer division truncates and Go converts only where told (chapter 01, conversions).

## Where in the code?

PassRate. passed / total divides ints before the conversion, so the fraction is lost. Convert each operand to float64 first.

## Ready? Write yes below once your answers are final.
yes
