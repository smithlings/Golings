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
2. A header comment directly above `package`: what the idea is and why it
   exists, the minimal syntax as a short example that is not the answer,
   and a `Done when:` line. The header explains the idea and the
   problem, not the repair: name the concept and where it was taught, and
   leave the exact function or pattern for the hints. The learner should
   be able to solve the exercise from the header and earlier chapters,
   but not by copying it. Aim for 3 to 15 lines. This is a
   guideline, not a limit: a judgement or mixed exercise may need a few
   more lines to set up the situation, but every line should earn its
   place.
3. The code is broken in one place, and the break is the idea being
   taught. It shows up as a compile error or a failing test. Do not hide
   typos for the learner to find.
4. Names from real programs: ports, invoices, log lines, HTTP routes. Use the
   reserved `example.com` and `.invalid` domains for hosts.
5. The file is `gofmt`-clean as shipped.
6. The `Done when:` line states the behaviour the tests check, not the
   steps to get there. Name every exported function, variable and type the
   tests use; `verify done` fails if one is missing. The header's example
   must not be the fix with the names changed.
7. Support fades. Chapters 01 to 06 may keep a short numbered TODO list
   above the `Done when:` line, because there the syntax is the lesson.
   From chapter 07 on there is no TODO list, only the `Done when:` line.

## The test file

- Failure messages say what happened and what was expected, and stop
  there: `Average(1, 2) = 1, want 1.5`. Explaining why the result is wrong
  is fine; naming the function or line that fixes it is not.
- Prefer table-driven tests and `Example` functions with `// Output:`.
- An exercise about a common mistake makes that mistake fail in the test,
  so the learner sees it happen.
- Tests check every claim in the `Done when:` line. Use more than one input
  (different data, ties, empty input, zero and negative sizes) so that
  matching the fixture cannot pass. When a claim cannot be checked, such
  as the quality of a written log, the header and the test comment say so.
- Tests do not use the network. Use `httptest` and `t.TempDir`.
- Prefer `testing/synctest` for anything involving time: inside its bubble
  `time.Sleep` costs nothing and cannot flake. A real sleep is allowed when
  the lesson needs one, with a comment saying why.
- When a check reads the source (`go/ast`, `go/doc`), a correct answer
  written another way can still fail it. Put the house comment (copy it
  from `24_idioms/01_router_status/router_test.go`) above such checks, and
  keep each check as narrow as the lesson allows.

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
- **Hints.** Every exercise has `solutions/<path>/HINTS.md`: a line of
  instructions, then 2 to 4 `## ` sections. `golings hint <name>` shows one
  more each time. They go from far to near: the first says where to look
  or which idea applies, the middle ones explain the mechanism, and only
  the last comes close to the fix without being the code. The heading is
  the hint in a few words; the text under it says more. A recall
  exercise's first hint must not name the recalled idea, only the
  symptom; an A/B exercise's hints cover the code, never the choice.
- **Recall.** The last exercise of chapters 08 to 26 brings back an
  earlier idea without naming it. guides/recall.md has the rules and the
  plan.
- **Predictions.** Put a `PREDICT.md` next to the code: a line or two of
  instructions, then one `## ` heading per question. The runner runs
  nothing while a heading has no text under it, and it keeps the first
  filled-in copy in `.golings/predictions/` to show next to later runs.
  End the file with the heading "Ready? Write yes below once your answers
  are final." (predict.Submit), so an editor that saves as you type cannot
  lock in half a sentence; CHOOSE.md ends the same way. The solution's copy
  is filled in with the reference answers and a yes.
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
- **Cost is not a grade.** Each stage file after the first carries a
  one-line `// Reference: <why the reference's change was this size>`.
  The runner shows it with the reference's diff and tells the learner to
  ask people, not the runner, whether their design was good. Only stage an
  exercise where an early choice clearly makes later stages cheaper, and
  write the reference's stage 1 the way a careful developer would without
  knowing the later stages. Hindsight in the reference makes the
  comparison unfair.
- **Speed and memory.** A staged exercise with a `Benchmark` function in its
  tests also gets a performance report. When a stage first passes, the
  runner runs the benchmarks on the learner's code and, through
  `go test -overlay`, on the reference copy for that stage. It reports the
  difference in coarse bands (about the same, about 2x) and keeps the
  result in `.golings/`. Add a benchmark only where the stages create a
  real tradeoff, such as `[]rune` allocating where byte slicing does not.

- **Choosing between designs.** A judging exercise has a `CHOOSE.md` and
  a `compare/` directory under its `solutions/<path>/`, so the answers are not beside the exercise. Once the tests pass, the
  runner shows `compare/a` and `compare/b` as A and B, in a random order
  it keeps in `.golings/choices/`. `CHOOSE.md` is in the `PREDICT.md`
  format: the first answer must start with A or B ("which would you rather
  change for this coming requirement?"), and the rest ask why. The runner
  keeps the first copy that answers every question, then shows
  `compare/change.md` (the requirement), the diffs from `a` to `a_changed`
  and `b` to `b_changed`, and `compare/reasoning.md`. Then it adds "Which
  of these is yours closer to?" to `CHOOSE.md`; any answer finishes the
  exercise. The tests for the requirement go in `compare/testdata/`, and
  `compare/` holds no other test file. Both designs must be code a
  careful Go programmer would write. The reasoning says which one wins
  under the change and names a change under which the other would win.
  In the reasoning, write `{a}` and `{b}` for the designs. The runner
  replaces them with the labels the learner saw, which may be swapped.
  22_library_design/03_small_surface is the example.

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
go run ./cmd/golings verify done        # each Done when line names what the tests use
go run ./cmd/golings verify compare     # designs pass the tests, changed designs pass the change's
go run ./cmd/golings verify headers     # solution headers match the exercise headers
```

Read the failure of a new exercise before you call it done, and check that
it fails for the reason its `Done when:` line implies.
