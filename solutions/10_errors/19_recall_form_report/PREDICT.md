# Predict before you run

Read report.go and report_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Writing to a nil map, from 07_maps/02.

## Where in the code?

The assignment to r.byField[field] in Add. Nobody has made the map of a zero
Report, so byField is nil and the first Add panics. Add has to make the map
when it is still nil.

## Ready? Write yes below once your answers are final.
yes
