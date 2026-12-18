# Predict before you run

Read router.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What does Status("GET", "5") return, and why?

200. CutPrefix returns the path unchanged when the prefix is missing, and
the ok that says so is thrown away. Atoi then reads "5" as user 5, which is
in range.

## Which other request would get a status this code should not give?

Any path that is a bare number from 1 to 100, such as "42". A path like
"/users/abc" is fine by luck: the Atoi error is thrown away too, but the
zero it leaves is out of range.

## Ready? Write yes below once your answers are final.
yes
