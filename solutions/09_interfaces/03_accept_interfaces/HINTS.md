Hints for this exercise, from far to near. Take one at a time.

## Look at the parameter types

The test passes a bytes.Buffer and a strings.Reader, but the functions
ask for a file and a path. Compare what they take with what the test gives.

## Ask only for what the function uses

WriteReport only writes and CountErrors only reads, so the standard io
interfaces describe them. Anything with the right method can then be
passed in.

## Change both signatures, then the reading code

Make WriteReport take an io.Writer, and CountErrors take an io.Reader
instead of the path. Read lines with a bufio.Scanner, and return its Err
after the loop.
