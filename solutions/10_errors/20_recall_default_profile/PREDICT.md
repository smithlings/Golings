# Predict before you run

Read profile.go and profile_test.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## Which idea from an earlier chapter do you think this is?

A function gets a copy of the pointer, from 04_functions/04.

## Where in the code?

The one line in reset. p = &Profile{...} makes a new profile and lets the p of reset point to
it. The p of Start still has the damaged values, and those are saved, so the next start
finds them again. *p = Profile{...} writes into the profile that both of them point to.

## Ready? Write yes below once your answers are final.
yes

