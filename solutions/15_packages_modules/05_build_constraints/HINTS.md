Hints for this exercise, from far to near. Take one at a time.

## Try the cross-compile from the header

Build for each of the four systems the test names, and read the errors.
One file is compiled in places you did not intend.

## File names and constraint lines are different mechanisms

A file name suffix works only for real GOOS or GOARCH values. unix is not
one of them, so it is just part of the name. It is valid in a //go:build
line, though.

## Give suffix_unix.go a constraint line

Add a //go:build line using the unix tag at the very top of the file,
followed by a blank line before the package clause. Check that all four
GOOS builds work.
