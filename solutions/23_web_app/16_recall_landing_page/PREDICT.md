# Predict before you run

Read landing.go and landing_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Work that should happen once, from 12_goroutines/04.

## Where in the code?

The function page. Two requests can both see that tmpl is nil, and then both
parse the template. They also read and write tmpl at the same time, which is a
data race. Put the parsing into sync.OnceValue.

## Ready? Write yes below once your answers are final.
yes
