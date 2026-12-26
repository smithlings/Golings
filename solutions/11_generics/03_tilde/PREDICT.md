# Predict before you run

Read money.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## As shipped, does the Sum([]int{1, 2, 3}) check in the test run and pass?

No, it does not run at all. Cents and Celsius are not in the list of types
that Number allows, so the test file does not compile. When a package does not
compile, none of its tests run, not even the correct one for ints.

## After your fix, would Sum([]time.Duration{...}) compile?

Yes. time.Duration is a type of its own, but it is defined as an int64. ~int64
means "int64 and every type defined from it", so Sum accepts it.

## Ready? Write yes below once your answers are final.
yes
