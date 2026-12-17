Hints for this exercise, from far to near. Take one at a time.

## The work is in example_test.go, not money.go

The check test reads that file and looks for examples by name. ExampleParse
exists, but go test does not treat it as a test yet.

## A comment decides whether an example runs

go test only runs an example that ends with an Output comment. Compare what
the example prints with what you would write there. A second example
documents a method by naming the type and the method after Example, joined
with an underscore.

## Add the output line and a second example

Put `// Output:` at the end of ExampleParse followed by what it prints. Then
write an example for the String method of Money, with a negative Cents
value, and give it an Output comment too.
