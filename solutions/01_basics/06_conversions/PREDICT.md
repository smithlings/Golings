# Predict before you run

Read conversions.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does Label(8080) return as shipped?

Not "port 8080". string(rune(8080)) is the character with code point
8080 (U+1F90, a Greek letter), so the result is "port " followed by that
one character. Use strconv.Itoa for digits.

## What does Average(1, 2) return as shipped?

1. (1 + 2) / 2 is integer division and gives 1 before float64 sees it.

## Ready? Write yes below once your answers are final.
yes
