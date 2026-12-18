# Predict before you run

Read gocmp.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Two profiles are identical except that one has Tags nil and the other Tags []string{}. What does Same return?

false. reflect.DeepEqual treats a nil slice and an empty slice as
different, even though both have length 0 and range over nothing.

## Ready? Write yes below once your answers are final.
yes
