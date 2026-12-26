# Predict before you run

Read temperature_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## With -tags mutant, two of the three assertTemp calls fail. Which file and line does each failure point at?

Both point at temperature_test.go:8, the t.Errorf line inside assertTemp. A
failure is reported at the line that calls t.Errorf, so you cannot see which
of the three checks failed. With t.Helper() in assertTemp, Go reports the line
that called the helper instead.

## Ready? Write yes below once your answers are final.
yes
