Hints for this exercise, from far to near. Take one at a time.

## Look at the first line of testdata/greeter/go.mod

The module name there is only "greeter", but the code is published at a
full repository path. On your computer that works, because all the code is
already there. Somebody else has only the path to find it.

## Import paths start with the module path

Every import of a package inside the module is the module path plus the
directory. So when the module name changes, imports that used the old
name no longer resolve. After the change, go run ./cmd/greet inside the
directory shows you which ones.

## Change the name in go.mod, then every import that used it

CHANGELOG.md says that the next release is v2.0.0, so the path ends in /v2. Set
the module line to that path, and start the import in cmd/greet/main.go with it.
The directories keep their names: there is no directory v2.
