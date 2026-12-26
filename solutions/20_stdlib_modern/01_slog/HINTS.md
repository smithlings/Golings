Hints for this exercise, from far to near. Take one at a time.

## Compare the output with the test
Run the test and read how the log line differs from what it wants. Both the
format and the content of the line are off.

## Structure instead of a sentence
Handlers write the key-value pairs, so the message should be a short fixed
text and the data should go in as attributes. JSON output comes from a
different handler than text, and the level set on the handler drops lower
records.

## Fix the logger, then the call
In NewLogger use the JSON handler and a level that drops debug. In LogRequest
remove the debug line, and call Info with the message request and the four
attributes. duration_ms must be a number made from the Duration.
