# Predict before you run

Read suffix_unix.go and suffix_windows.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Does go build succeed on Linux? On Windows (GOOS=windows)?

Linux builds: suffix_windows.go is skipped by its suffix and
suffix_unix.go is included. Windows fails with exeSuffix redeclared:
_unix is not a recognised file name suffix, so suffix_unix.go is compiled
on every OS, next to suffix_windows.go.

## Ready? Write yes below once your answers are final.
yes
