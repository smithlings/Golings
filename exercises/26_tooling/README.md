# Tooling: let the machine look

Most of the time spent on a bug goes into finding it. Go ships tools that
find whole classes of problems faster than reading code does. Each exercise
here starts from a symptom; this table maps symptoms to tools.

| Problem | Go tool | Elsewhere |
| --- | --- | --- |
| a bug a checker could spot (copied lock, bad format verb) | `go vet ./...` | ESLint, Pylint, javac `-Xlint`, SpotBugs |
| which lines do my tests run? | `go test -cover`, `-coverprofile` | Istanbul/c8, coverage.py, JaCoCo |
| where does the time go? | `go test -bench -cpuprofile`, `go tool pprof` | Chrome DevTools, py-spy, cProfile, async-profiler |
| a race that crashes once a week | `go test -race` | ThreadSanitizer (C, C++, Rust), none built in for Java or Python |
| the same edit at 36 call sites | `gofmt -r`, `go fix` | jscodeshift, LibCST, OpenRewrite |
| a chore no tool does yet | `go/parser`, `go/ast`, `go/types` | the TypeScript compiler API, Python `ast`, JavaParser |
| which commit broke it? | `git bisect run` | the same in every language |

## Commands

```
go vet ./...                                    # checks that go test runs only part of
go test -coverprofile=c.out ./pkg               # coverage per package
go tool cover -html=c.out                       # open it in a browser, unrun lines in red
go tool cover -func=c.out                       # or per function, as text

go test -run '^$' -bench Build -cpuprofile cpu.out ./pkg
go tool pprof -top cpu.out                      # sorted by flat: time in the function itself
go tool pprof -top -cum cpu.out                 # sorted by cum: including what it calls
go tool pprof -list 'Build' cpu.out             # time per source line

go test -race ./...                             # fails any test where a race happens

gofmt -r 'PATTERN -> REPLACEMENT' -l ./dir         # -l lists, -w writes
go fix ./...                                    # applies the fixes the fix tool suggests, such as modernising old APIs

git bisect start BAD GOOD
git bisect run sh -c 'go build -o /tmp/app . || exit 125; /tmp/app | grep -q WANT'
git bisect reset
```

## Rules the exercises drill

1. Run `go vet` before you read code for a bug. `go test` runs only a few
   of its checks; `copylocks`, for one, needs a full `go vet`.
2. Coverage tells you what is not tested, never what is. A line can run
   without any assertion that would notice it breaking.
3. Profile before you optimise, and read flat and cum separately. The code
   that looks expensive, such as a regexp, is often not where the time goes.
4. The race detector reports only races that happen during the run. It
   needs a test that does the concurrent thing; it cannot find a race in
   code no test runs.
5. For a change at many call sites, rewrite by syntax, not text. A pattern
   matches whole expressions, so `f(a+b, c)` swaps cleanly.
6. When no tool does the check you need, write one. `go/ast` gives syntax,
   `go/types` adds types. Test it on a corpus with planted problems, both
   ones it must find and ones it must leave alone.
7. In `git bisect run`, exit 125 means "cannot test this commit". A commit
   that does not build is not a bad commit.
8. A checker reports patterns, not bugs. Triage its findings: follow each
   one to the code that depends on it, fix the ones that break something,
   and leave the ones written that way on purpose.

Further reading: [cmd/vet](https://pkg.go.dev/cmd/vet),
[The cover story](https://go.dev/blog/cover),
[Profiling Go programs](https://go.dev/blog/pprof),
[Data race detector](https://go.dev/doc/articles/race_detector),
[gofmt](https://pkg.go.dev/cmd/gofmt),
[go/ast](https://pkg.go.dev/go/ast), the
[go/types tutorial](https://github.com/golang/example/tree/master/gotypes),
and [git bisect](https://git-scm.com/docs/git-bisect).
