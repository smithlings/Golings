Hints for this exercise, from far to near. Take one at a time.

## The exercise is in the test file

Open bytesize_test.go. The example calls Format four times and prints,
but the comment under Output is empty, so there is nothing to match.

## Output compares printed text, line by line

Each Println becomes one line of the Output comment, written as `// `
followed by the text. Work out what Format returns for each number by
reading its code: under 1024 it is bytes, then it divides by 1024 per unit.

## Run it and copy what you worked out

Write the four expected lines in the same order as the calls. If one is
off, the failure message shows the text Format actually printed, which you
can compare with your arithmetic.
