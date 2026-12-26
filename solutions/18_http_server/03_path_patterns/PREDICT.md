# Predict before you run

Read routes.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## What status and body does GET /courses/1/lessons/2 get from the shipped mux?

200 and "course 1/lessons/2". A pattern that ends in a slash matches every
path that starts with it. The handler then takes everything after /courses/ as
the id, slashes included.

## And POST /courses/ ?

200 and "course " with nothing after it. The pattern names no method, so it
matches POST as well as GET. The id is empty here, and the handler does not
check that.

## Ready? Write yes below once your answers are final.
yes
