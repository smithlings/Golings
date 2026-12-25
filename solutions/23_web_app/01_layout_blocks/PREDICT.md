# Predict before you run

Read layout.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does Render(w, "home") put inside <main>, and why?

The content of the page that was parsed last. That is often "About this app",
even though you asked for home. base.Parse adds the page to base itself and
returns base, so both entries of the map are the same template. The second
"content" replaces the first.

## Run the tests a few times. Does the failure always name the same page?

No, although it may look like it. A range loop over a map has no fixed order,
so either page can be parsed last. The two do not have the same chance: here
"about" came last in about 9 of 10 runs, with Go 1.27. So you may need many
runs to see the other one. A bug that changes from run to run often comes from
shared data.

## Ready? Write yes below once your answers are final.
yes
