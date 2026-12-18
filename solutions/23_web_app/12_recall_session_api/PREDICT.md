# Predict before you run

Read the code and its test, then write your answer under each question and
save. The runner does not run the tests until every question has an answer.
It keeps your first answers, so you can compare them with what the tests
show.

## Which idea from an earlier chapter do you think this is?

Unexported struct fields and encoding/json (chapter 08). The package encoding/json cannot see a lowercase field, so it leaves it out without an error.

## Where in the code?

The csrfToken field of Account. Its json tag does nothing because the field is not exported, so json.Marshal in Handler drops it.

## Ready? Write yes below once your answers are final.
yes
