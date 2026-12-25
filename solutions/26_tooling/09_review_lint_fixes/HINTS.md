Ask for one hint at a time. They say how to read, not what is wrong.

## Ask what each warning wanted
For every change, say in one sentence what the linter was afraid of. Then see whether the new
line takes the danger away or only the warning.

## Two lines that look the same
The comment on Store says what Close does. Think through both places where it is called, and
what is lost if it fails there.

## Try the values that the tests leave out
Every test is green. List what each function can be given, and find what no test gives it.
