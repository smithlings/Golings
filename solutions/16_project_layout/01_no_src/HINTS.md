Hints for this exercise, from far to near. Take one at a time.

## Look at where the files sit in testdata/project

go.mod is at the root, but main.go and the todo package are one level
down. The tests want the main package at the root itself.

## The module root is the source root

Import paths are the module path plus the directory, so an extra
directory shows up in every path. Moving files up removes it from the
path of each package below.

## Move the files, then fix the import

Move main.go up beside go.mod and the todo directory with it, then delete
the empty src. In main.go, drop the src part from the todo import path.
Run go vet ./... and go run . to check.
