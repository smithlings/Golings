Hints for this exercise, from far to near. Take one at a time.

## Two func main in one directory

main.go and server.go are both package main at the module root. The
go tool cannot build two commands from one package.

## One directory per command, shared code in internal

Each binary gets its own directory under cmd, named after it. The items
function is used by both, so it belongs in its own package under
internal, not in either command.

## Create three directories and split the files

Put main.go in cmd/todo and server.go in cmd/todo-server. Move items to
internal/store as package store with a capital letter on its name, and
have both commands import it with the module path and call store.Items.
