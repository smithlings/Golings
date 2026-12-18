# Predict before you run

Read quote.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## The server answers 503 with the body "maintenance". What do Quote's two results hold?

"maintenance" and a nil error. client.Get only fails when no response
arrives; a 503 is a valid response, so the error page comes back as the
quote.

## Ready? Write yes below once your answers are final.
yes
