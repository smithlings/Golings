# golings

Small broken Go programs that you fix one at a time. Each one teaches one
idea and is checked by `go test`. The early chapters cover the language
itself, and the later ones cover HTTP, databases, testing and how to lay out
a project.

## Requirements

- Go 1.27 or later. With an older `go` on your PATH and the default
  `GOTOOLCHAIN=auto`, the go command downloads 1.27 for you.
- A C compiler, because the runner uses `go test -race`, and the race
  detector needs cgo.
- Network access once, to download the modules in `go.mod`.

## Usage

```
git clone https://github.com/smithlings/golings && cd golings
go run ./cmd/golings watch
```

`watch` opens the first unfinished exercise and re-checks it every time you
save. Open the file it names, read the comment at the top, and follow the
TODO list. When the test passes, delete the `// I AM NOT DONE` line and
`watch` moves on.

Other commands: `list` shows progress, `run <chapter>/<exercise>` checks one
exercise, and `verify` checks them all. The answers are in `solutions/`,
with the same paths. Look there after you have a passing answer, to compare
your answer with ours.

Some later exercises ask more of you than a passing test. With a
`PREDICT.md`, nothing runs until you answer its questions. A staged
exercise adds tests one stage at a time, and the runner prints what each
stage cost you next to what it cost the reference solution. The runner
keeps your first predictions and the code from each stage in `.golings/`,
which git ignores.

## Chapters

| Chapter | Covers |
| --- | --- |
| 01_basics | packages, variables, constants and iota, unused names, strings and runes, conversions |
| 02_decisions | if with an init statement, short-circuiting, switch, fallthrough |
| 03_loops | for, range over ints and strings, labels, per-iteration loop variables |
| 04_functions | multiple results, named results, variadics, pointers, closures, defer |
| 05_slices | arrays, aliasing, capacity, the `slices` package, sorting, nil and empty |
| 06_structs | literals, copies, pointer receivers, constructors, embedding, comparison |
| 07_maps | comma-ok, nil maps, sorted keys, maps of structs, sets, the `maps` package |
| 08_json | tags, unexported fields, omitzero, decoders, custom marshalling |
| 09_interfaces | implicit interfaces, Stringer, io.Reader and io.Writer, type switches, nil pointers stored in interfaces |
| 10_errors | when to return, handle or log an error, plus wrapping, sentinels, error types, Join, panic and Close errors |
| 11_generics | type parameters, constraints, generic types, iterators |
| 12_goroutines | WaitGroup, Mutex, atomics, sync.OnceValue |
| 13_channels | close and range, select, semaphores, context, leaks, worker pools |
| 14_testing | table tests, helpers, TempDir, t.Context, b.Loop, synctest |
| 15_packages_modules | exported names, package naming, internal, module paths, build constraints, doc comments |
| 16_project_layout | no src/, cmd/ and internal/, grab-bag packages, when to stay flat |
| 17_http_client | closing bodies, status codes, timeouts, headers, concurrent requests |
| 18_http_server | ServeMux patterns, JSON responses, middleware, graceful shutdown, a REST API |
| 19_databases | database/sql with SQLite: placeholders, rows, transactions, NULL |
| 20_stdlib_modern | slog, durations, flag sets, embed, os.Root, html/template |
| 21_ecosystem | testify, go-cmp, errgroup, cobra, x/time/rate |
| 22_idioms | rewriting code that works but reads badly, and the bugs untidy code hides |
| 23_instinct | predicting before running, shrinking a bug to a reproduction, paying for a design in later stages |
| 24_latest_stdlib | what is new in Go 1.27, rebuilt for every release |

Chapters 10, 16 and 21 to 24 each have a README with more background.

## Not included

- Installing Go and setting up an editor. Follow [go.dev/doc/install](https://go.dev/doc/install).
- A guided course. The exercises assume you read the comment at the top of
  each file, and the [Go tour](https://go.dev/tour) or a book alongside.
- unsafe, cgo, reflection and assembly.

## Known quirks

- `go build ./...`, `go vet ./...` and your editor report errors under
  `exercises/`. They are the exercises. Use the runner, which builds one
  exercise at a time.
- The first check of each exercise takes about a second while `-race`
  builds it. The first exercise in 19_databases takes longer, because it
  compiles the pure-Go SQLite driver.
- 14_testing/04_temp_dir leaves a `report-test*` directory in your temp
  directory every time it runs unsolved. That is the bug it teaches. Delete
  them once you have solved it.
- Untested on Windows. CI runs Linux and macOS.

## Guides

- [Writing an exercise](guides/writing-exercises.md)
- [The latest_stdlib chapter and its rotation](guides/latest-stdlib.md)
- [Credits and further reading](CREDITS.md)

## Licence

MIT. See [LICENSE](LICENSE).

## Lore

The name and the format come from [rustlings](https://github.com/rust-lang/rustlings).

This started as something for my friends and I to play and learn go. Some of us have been using it prior to major std lib changes like `slices` came out.
