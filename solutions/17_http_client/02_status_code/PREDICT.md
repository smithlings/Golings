# Predict before you run

Read quote.go, then write your answer under each question and save. The
runner does not run the tests until every question has an answer. It keeps
your first answers, so you can compare them with what the tests show.

## The server answers 503 with the body "maintenance". What do Quote's two results hold?

"maintenance" and a nil error. client.Get returns an error only when it gets
no answer at all. A 503 is an answer, so for client.Get everything went well.
Quote does not look at resp.StatusCode and returns the error page as if it
were the quote.

## Ready? Write yes below once your answers are final.
yes
