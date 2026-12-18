# Predict before you run

Read settings.go and settings_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

Maps are references; assigning one does not copy it (chapter 07, clone and overrides).

## Where in the code?

For. cfg := defaults shares the package map, so overrides leak into later calls. Start with maps.Clone(defaults).

## Ready? Write yes below once your answers are final.
yes
