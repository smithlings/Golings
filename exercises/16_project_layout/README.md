# Project layout

The Go team's guide to laying out a module is
[Organizing a Go module](https://go.dev/doc/modules/layout). It is short.
[golang-standards/project-layout](https://github.com/golang-standards/project-layout)
is a popular community repo that collects common directory names. Its README
says it is not an official standard from the Go team. The exercises use its
names (`cmd/`, `internal/`) and do not copy its whole tree.

The tests in this chapter check these rules:

- `go.mod` is at the project root. The directory that holds it is the
  module root, and every import path starts from there.
- There is no `src/` directory. That habit comes from GOPATH and from Java's
  `src/main/java`. In a module, it only adds `/src` to every import path.
- A small library is one package at the root, imported by the module path
  itself. Split a package when it starts doing two jobs.
- Each binary is a `main` package in its own directory. With several, they
  go in `cmd/<name>/main.go`. A project with one small command can keep it
  at the root.
- Code that other modules must not import goes under `internal/`. The go
  command refuses imports of it from outside the module. In an application,
  nearly everything belongs there.
- `pkg/` is optional. Some projects put packages meant for other modules
  there, and many put them at the root instead.
- No package is called `utils`, `common` or `helpers`. A package name is
  part of every call to it, so `slug.Make` says more than `utils.Slugify`.
- Group code by what it does. `models/`, `interfaces/` and `constants/`
  spread one feature across three folders.

A service with two binaries usually looks like this:

```
go.mod              module github.com/acme/shorty
cmd/
  shorty/main.go    the CLI
  shortyd/main.go   the server
internal/
  store/
  code/
```

The other directories in project-layout (`api/`, `configs/`, `scripts/`,
`deployments/`, `docs/`) hold files that are not Go. Add one when you have
files to put in it.
