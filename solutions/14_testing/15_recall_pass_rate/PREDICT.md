# Predict before you run

Read passrate.go and passrate_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Integer division, from 01_basics/06: dividing two ints drops the fraction.

## Where in the code?

The last line of PassRate. passed / total divides two ints, so it gives 0
unless every test passed. Then 0 * 100 is 0, and float64 cannot bring the
fraction back. Convert both numbers first: float64(passed) / float64(total) *
100.

## Ready? Write yes below once your answers are final.
yes
