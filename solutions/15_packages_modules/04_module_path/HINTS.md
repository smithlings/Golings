Hints for this exercise, from far to near. Take one at a time.

## Look at the first line of testdata/greeter/go.mod

The module name there is only "greeter", but the code is published at a
full repository path. Run go run ./cmd/greet inside the directory to see
what else breaks.

## Import paths start with the module path

Every import of a package inside the module is the module path plus the
directory. So when the module name changes, imports that used the old
name no longer resolve.

## Change the name in go.mod, then every import that used it

Set the module line to the path from the header, and update the import in
cmd/greet/main.go to start with that path.
