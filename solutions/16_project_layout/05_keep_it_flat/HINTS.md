Hints for this exercise, from far to near. Take one at a time.

## Count the directories against the code

Forty lines of code are spread over six directories, each named for a kind
of thing. The goal is a single package at the module root.

## Group by what the code does

models, constants, interfaces and helpers each hold a few lines used in
one place. Merge them into one package semver, and ask whether the
Comparer interface with its one implementation earns its place.

## Flatten into one file

Put the type, the constants, the helper (unexported), Parse and Compare
in semver.go at the root, and move the test next to it. Drop the
interface and the DefaultComparer type, change the test to call the plain
function, and delete all the directories.
