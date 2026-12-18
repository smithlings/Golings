# golings

Small broken Go programs that you fix one at a time. Each one teaches one
idea and is checked by `go test`. The early chapters cover the language
itself, and the later ones cover HTTP, databases, testing and how to lay out
a project.

## About golings

golings teaches what a test can check: syntax, what the standard library
does, and a good share of Go's idioms. It does not teach most of what makes
someone good at Go. Taste, judgement about API design, knowing when an
abstraction is worth its cost, reading a codebase you did not write, and
debugging something that only breaks under real load are all things a green
test cannot show you, and I have not found a way to grade them by machine.
The judgement chapters (22 to 25) are my attempt to get closer, and they are
still thin.

So I want to be realistic about the limits. This project will fail to teach
a lot of what I wish it could. Some of the shortcomings I hope to work on
are a way to assess the written reasons the judging exercises already ask
for (the runner records your answer but cannot tell a sound one from an empty
one), more practice reading other people's code, and clearer ways to show
that a solution is good and not just passing. I cannot promise when, or that I will
get all of them right, and some of them may never be checkable by a runner
at all.

Please do not read `list` as a measure of how much you know. A finished
chapter means the tests passed, not that you understand the idea well
enough to use it on a problem nobody has written an exercise for. The
[Instinct](#not-included) section below says the same thing more bluntly.

What I hope most is that you enjoy the process: the small moment when a
failing test turns green, or when a bit of Go you did not know makes a
function shorter. If you finish with a few of those, and then start a
program of your own, golings has done its job.

## Requirements

- Go 1.27 or later. With an older `go` on your PATH and the default
  `GOTOOLCHAIN=auto`, the go command downloads 1.27 for you.
- A C compiler, because the runner uses `go test -race`, and the race
  detector needs cgo. On Windows that means a MinGW-w64 gcc on PATH
  (for example from MSYS2 or the winget package of the same name).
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
`PREDICT.md`, nothing runs until you answer its questions and write `yes`
under the last one, so a half-typed answer is never kept. A staged
exercise adds tests one stage at a time, and the runner prints what each
stage cost you next to what it cost the reference solution. The runner
keeps your first predictions and the code from each stage in `.golings/`,
which git ignores.

Some later exercises also check how your code is written, by reading the
source. Code rarely has only one right answer, and a correct solution
written another way can fail those checks. When that happens the check is
wrong, not you, and we are sorry for the trouble: this is hard to grade by
machine. Comment out your version, copy ours from `solutions/`, and compare
the two. Seeing what we were going for, and where you disagree, is part of
the lesson.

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
| 22_library_design | usable zero values, accept interfaces and return structs, a small exported surface, options against config structs, Example functions, sentinel errors as API, not breaking callers, rate-limit middleware tracing a bug to the library behind it |
| 23_web_app | template layouts, XSS and trusted types, form errors with 422, Post/Redirect/Get, handler dependencies, session cookies, CSRF with CrossOriginProtection, a multi-file notes app (sessions, SQLite) to debug |
| 24_idioms | habits from other languages rewritten the Go way: ok and err checks, zero values over getters, early return, range over index loops, no bool flags, error strings and %w, errors over panic, names that do not stutter, searching the standard library source |
| 25_instinct | predicting before running, shrinking a bug, breaking code before fixing it, fuzz failures, parts that fail together, a debugging log, blast radius, staged refactors and their cost |
| 26_tooling | go vet, coverage, pprof, the race detector, gofmt -r rewrites, go/ast and go/types checkers, git bisect |
| 27_latest_stdlib | what is new in Go 1.27, rebuilt for every release |

Chapters 10, 16 and 21 to 27 each have a README with more background.

## Not included

- Installing Go and setting up an editor. Follow [go.dev/doc/install](https://go.dev/doc/install).
- A guided course. The exercises assume you read the comment at the top of
  each file, and the [Go tour](https://go.dev/tour) or a book alongside.
- unsafe, cgo, reflection and assembly.
- Instinct. Chapters 24 to 26 show judgement habits once each, but habits
  come from practice. Build something of your own alongside and after
  golings: that is where the habits stick. This is a known issue, and I
  don't think I can possibly address it in this project. I may or may not
  create a Debuglings in the future, because I believe this is a skill
  worth teaching way beyond minor syntax.

## Staying up to date

golings changes often. Pull before you start a session:

```
git pull --rebase --autostash
```

`--autostash` sets your edited exercise files aside for the pull and puts
them back after. Without it, git refuses to rebase while they have changes.

If you use [lefthook](https://github.com/evilmartians/lefthook)
(`lefthook install`), it checks for you. After a checkout or merge it prints
a line when your branch is behind its upstream, and it refuses a push from a
branch that is behind. It only fetches: it never pulls or changes your
files, and offline it does nothing. To push anyway, use
`git push --no-verify` or `LEFTHOOK_EXCLUDE=behind git push`.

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
- Windows is in CI (Linux, macOS and Windows) but no learner has used it
  there yet. Expect rough edges, and use Git Bash or WSL if the runner
  misbehaves in PowerShell. The git hooks in lefthook.yml are POSIX shell,
  so they need Git for Windows or WSL.
- 26_tooling/07_find_regression needs git. 26_tooling/01_lost_hits fails
  `go vet` as shipped, on purpose.
- 24_idioms/08_search_std_must needs the Go source in `$(go env GOROOT)/src`,
  which some Linux packages split out.
- `go.mod` pins the toolchain to go1.27.5, and two exercises refuse to run on
  any other release because their answers depend on it. With the default
  `GOTOOLCHAIN=auto`, the go command downloads it for you.

## Guides

- [Writing an exercise](guides/writing-exercises.md)
- [The latest_stdlib chapter and its rotation](guides/latest-stdlib.md)
- [Credits and further reading](CREDITS.md)

## Licence

MIT. See [LICENSE](LICENSE).

## Lore

The name and the format come from [rustlings](https://github.com/rust-lang/rustlings).

This started as something for my friends and I to play and learn go. Some of us have been using it prior to major std lib changes like `slices` came out.
