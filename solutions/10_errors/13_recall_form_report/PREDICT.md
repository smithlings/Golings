# Predict before you run

Read report.go and report_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Writing to a nil map (chapter 07). The zero Report has a nil map, and
assigning into a nil map panics.

## Where in the code?

The assignment in Add. byField is never initialised for a zero Report.
Create the map on first use inside Add.

## Ready? Write yes below once your answers are final.
yes
