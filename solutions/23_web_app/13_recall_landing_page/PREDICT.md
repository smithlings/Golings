# Predict before you run

Read landing.go and landing_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Work meant to happen once, started from many goroutines (chapter 12, once).

## Where in the code?

page(). It checks tmpl == nil and then parses, with no synchronisation. Wrap the parse in sync.OnceValue.

## Ready? Write yes below once your answers are final.
yes
