Hints for this exercise, from far to near. Take one at a time.

## Run the test from another directory
The code works only from the package directory. See what it does with the
file.

## go:embed puts files in the binary
A directive above a package-level variable compiles the file's text into the
program, with the path relative to the source file. Then nothing is read at
run time.

## Embed into a string, parse once
Add a blank import of embed, put the go:embed directive for
templates/welcome.txt over a string variable, and parse the template at
package level with template.Must. Welcome then only executes it.
