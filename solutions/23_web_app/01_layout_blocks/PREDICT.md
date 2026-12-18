# Predict before you run

Read layout.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does Render(w, "home") put inside <main>, and why?

Whichever page was parsed last, which may well be "About this app".
base.Parse adds the page's templates to base and returns base, so both map
entries point to the same set, and the second {{define "content"}} replaces
the first.

## Run the tests a few times. Does the failure always name the same page?

No. The loop ranges over a map, so the parse order changes from run to run
and so does the page that wins. A bug that moves around like this usually
means shared state.

## Ready? Write yes below once your answers are final.
yes
