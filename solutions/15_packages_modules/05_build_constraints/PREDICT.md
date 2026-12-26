# Predict before you run

Read suffix_unix.go and suffix_windows.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Does go build succeed on Linux? On Windows (GOOS=windows)?

On Linux it succeeds, on Windows it fails with "exeSuffix redeclared in this
block". Go knows the ending _windows, so it uses suffix_windows.go only there.
It does not know _unix as a file ending, so suffix_unix.go is used on every
system. On Windows both files are used and both declare exeSuffix.

## Ready? Write yes below once your answers are final.
yes
