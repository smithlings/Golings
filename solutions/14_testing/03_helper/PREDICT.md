# Predict before you run

Read temperature_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## With -tags mutant, two of the three assertTemp calls fail. Which file and line does each failure point at?

Both point at temperature_test.go:8, the t.Errorf line inside assertTemp,
not at the assertTemp calls in TestParseCelsius. Without t.Helper the
reported line is where t.Errorf is called.

## Ready? Write yes below once your answers are final.
yes
