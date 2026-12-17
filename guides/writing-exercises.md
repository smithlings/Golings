# Writing an exercise

Use chapter 01 as the model for new exercises.

## Layout

```
exercises/NN_chapter/NN_idea/idea.go       the file the learner edits
exercises/NN_chapter/NN_idea/idea_test.go  the checker, which the learner reads
solutions/NN_chapter/NN_idea/...            the same files, solved, marker removed
```

- One directory per exercise, one package per directory. The package is
  named for the idea without its number (`02_range_int` is `package
  rangeint`), unless that name would shadow a package the file imports.
- The runner treats any directory with a `_test.go` file as an exercise and
  runs `go test -race` on it. It skips `testdata/`, and so does the go
  tool, which makes `testdata/` the place for nested modules (chapters 15
  and 16 use this).
- Test files are identical in `exercises/` and `solutions/`, except where
  the test is the exercise (below).

## The exercise file

1. Line 1 is `// I AM NOT DONE`, then a blank line. When the file has to
   start with a `//go:build` line, the marker and header go in a `doc.go`
   instead.
2. A header comment of 3 to 15 lines directly above `package`: what the idea
   is and why it exists, the minimal syntax as a short example that is not
   the answer, and a numbered TODO list. The learner should be able to solve
   the exercise from the header alone.
3. The code is broken in one place, and the break is the idea being
   taught. It shows up as a compile error or a failing test. Do not hide
   typos for the learner to find.
4. Names from real programs: ports, invoices, log lines, HTTP routes. Use the
   reserved `example.com` and `.invalid` domains for hosts.
5. The file is `gofmt`-clean as shipped.

## The test file

- Failure messages say what was expected and, where it helps, why:
  `Average(1, 2) = 1, want 1.5: convert before dividing`.
- Prefer table-driven tests and `Example` functions with `// Output:`.
- An exercise about a common mistake makes that mistake fail in the test,
  so the learner sees it happen.
- Tests do not use the network or sleep. Use `httptest` and `t.TempDir`,
  and `testing/synctest` for anything involving time.

## When the test is the exercise

In 14_testing and in 21_ecosystem/01_testify the learner writes or fixes the
test, so the test files in `exercises/` and `solutions/` differ and the
marker is in a non-test file. 14_testing grades the learner's tests with a
`check_test.go`. It reruns them against broken copies of the code (built
with `//go:build mutantN` tags), and each broken copy must make the
learner's tests fail. Some checks also parse the learner's test file with
`go/ast` to confirm its structure, such as `for b.Loop()`.

## Judgement exercises

The idioms and instinct chapters check judgement as well as code. Each
judgement exercise is checked by a test or by the runner, never by notes
the runner does not read.

- **Code that works.** An idiom exercise may ship code that compiles and
  mostly works. It still fails as shipped: a test parses the file with
  `go/ast` and reports the habit, and a table case catches the bug the
  untidy code hides. The message names the problem, not the fix.
- **Predictions.** Put a `PREDICT.md` next to the code: a line or two of
  instructions, then one `## ` heading per question. The runner runs
  nothing while a heading has no text under it, and it keeps the first
  filled-in copy in `.golings/predictions/` to show next to later runs.
  The solution's copy is filled in with the reference answers.
- **Minimising.** The test proves the bug is still there across several
  inputs, so that hard-coding a result fails, and counts lines of code with
  `go/scanner` (01_minimise_repro has the helper).
- **Stages.** Stage 1 is the plain `_test.go` file. Stage N is
  `<name>_stageN_test.go`, starting with `//go:build stageN` and then a
  comment that gives the stage's instructions; the runner prints that
  comment when the stage is reached. The runner tests stage N with the
  tags `stage2,...,stageN`. Put the reference code for every stage in
  `solutions/<path>/testdata/reference/stageN/`: the runner compares the
  learner's change per stage with the change between those copies. The
  last stage's copy is the same as the solution. Check each reference
  copy against its own stage before you ship.

## Current Go

The repo targets the Go version on the `go` line of `go.mod`. Where older
material (including the source book) shows one of the left-hand patterns,
teach the right-hand one:

| Old way | Teach instead |
| --- | --- |
| hand-written insert, delete, contains, index on slices | `slices.Insert`, `slices.Delete`, `slices.Contains`, `slices.Index` |
| `sort.Slice`, `sort.Ints` | `slices.Sort`, `slices.SortFunc` with `cmp.Compare` |
| collecting map keys in a loop to sort them | `slices.Sorted(maps.Keys(m))` |
| `for i := 0; i < n; i++` for a plain count | `for i := range n` |
| `interface{}` | `any` |
| `ioutil.*` | `io`, `os` |
| `wg.Add(1); go func() { defer wg.Done() }()` | `wg.Go(func() { ... })` |
| `atomic.AddInt64(&n, 1)` | `atomic.Int64` |
| gorilla/mux for methods and path parameters | `http.ServeMux` patterns such as `"GET /courses/{id}"`, and `r.PathValue` |
| `log.Printf` for structured output | `log/slog` |
| `errors.As(err, &target)` with a target variable | `errors.AsType[T](err)` |
| `for i := 0; i < b.N; i++` | `for b.Loop()` |
| `context.Background()` in tests | `t.Context()` |
| `x := v; p := &x` for a pointer to a value | `new(v)` |
| `github.com/google/uuid` | `uuid` (standard library since Go 1.27) |
| `strings.LastIndex` plus slicing | `strings.CutLast` |

In every exercise and solution, wrap errors with `%w` and check them with
`errors.Is` or `errors.As`, pass a `context.Context` as the first parameter,
and never make a test pass by ignoring an error.

## A chapter

- Exercises go from easy to hard. The first one is nearly solved.
- At least one exercise on a mistake people often make, such as writing to
  a nil map.
- The last exercise is `NN_mixed_<topic>`, and it needs this chapter and at
  least one earlier one.
- The final chapter, latest_stdlib, follows its own rotation rule:
  [latest-stdlib.md](latest-stdlib.md).

## Checking it

```
go run ./cmd/golings verify shipped     # every exercise fails and has its marker
go run ./cmd/golings verify solutions   # every solution passes
```

Read the failure of a new exercise before you call it done, and check that
it fails for the reason its TODO names.
