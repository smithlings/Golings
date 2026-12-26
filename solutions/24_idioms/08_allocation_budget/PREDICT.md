# Predict before you run

Read log.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## How many allocations does one call to Write make as shipped? A rough number is fine.

12, with Go 1.27 on a 64-bit computer. Another version of Go can give one or
two more or fewer. The tests here run with the race detector, which adds one,
so they may say 13.

## Which lines make them, and which one makes the most? (Afterwards, check with go build -gcflags=-m in this folder.)

The path makes the most, three: one to pass e.Path to Sprintf, one for the
text that Sprintf returns, and one for "path=" + that text. The time, the
status and the milliseconds make two each, and the method makes one. The last
two are strings.Join and the conversion to []byte, and each of them copies the
whole line.

## Ready? Write yes below once your answers are final.
yes
