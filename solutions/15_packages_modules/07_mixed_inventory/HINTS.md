Hints for this exercise, from far to near. Take one at a time.

## Three separate problems

Go through them one at a time: the module name, who can import stock, and
what Report prints. go vet ./... inside testdata/inventory shows the
first errors.

## Visibility and structure

The module line in go.mod should be the published path, and the import in
main.go starts with it. For stock, being importable only inside the module
means placing it under an internal directory. Cross-package use also
needs the function main calls to be exported.

## Make Report print the sorted lines

Move the package, fix the import path in main.go, and capitalise count.
In Report, loop over the keys in sorted order, using slices.Sorted over
maps.Keys, and write one line per item with the item and its count.
