Hints for this exercise, from far to near. Take one at a time.

## One stub, one loop
Summarize returns not implemented. The shape is a loop over lines with a
count kept per line.

## Read lines, parse fields, tally
Use bufio.Scanner and number the lines from 1. Skip lines with no fields,
split the rest with strings.Fields, and parse the status with strconv and the
duration with time.ParseDuration. Anything that does not parse must return an
error wrapping ErrMalformed with the line number.

## Slow ones get logged, then check the scanner
Count requests and errors (status 500 and over), and keep the largest
duration. For each request slower than slow call logger.Warn with the path
and the duration in whole milliseconds. After the loop, return the scanner's
error if there is one.
