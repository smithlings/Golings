# Predict before you run

Read settings.go and settings_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Assigning a map does not copy it, from 07_maps/08.

## Where in the code?

The line cfg := defaults in For. cfg and defaults are now the same map, so the
loop writes the overrides of one environment into the defaults. Every later
call sees them. Start with cfg := maps.Clone(defaults).

## Ready? Write yes below once your answers are final.
yes
