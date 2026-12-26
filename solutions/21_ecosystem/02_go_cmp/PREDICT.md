# Predict before you run

Read gocmp.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Two profiles are identical except that one has Tags nil and the other Tags []string{}. What does Same return?

false. reflect.DeepEqual says that a nil slice and an empty slice are
different, although both have length 0. For a profile that difference means
nothing, so Same needs a comparison where you can choose what counts.

## Ready? Write yes below once your answers are final.
yes
