# Predict before you run

Read routes.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What status and body does GET /courses/1/lessons/2 get from the shipped mux?

200 and "course 1/lessons/2". The "/courses/" pattern matches the whole
subtree and TrimPrefix keeps everything after it as the id.

## And POST /courses/ ?

200 and "course " with an empty id. A pattern with no method matches every
method, and nothing checks that the id is non-empty.

## Ready? Write yes below once your answers are final.
yes
