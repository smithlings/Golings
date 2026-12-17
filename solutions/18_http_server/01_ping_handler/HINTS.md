Hints for this exercise, from far to near. Take one at a time.

## The handler is empty
Ping does nothing yet, so the client gets the default answer. Look at what
the test expects in the body.

## w is a writer
The response body is whatever you write to w. Since w is an io.Writer, the
fmt functions that take a writer work on it. A status of 200 is sent on the
first write.

## Print the word and a newline to w
Use one of the fmt print functions that takes a writer, with the text pong.
The newline is part of the expected body.
