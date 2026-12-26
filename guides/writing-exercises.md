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
  runs `go test -race` on it. A directory with a `TRIAGE.md`, `REVIEW.md` or
  `FIRST.md` is an exercise too, without tests (see "Exercises without code
  to fix"). The runner skips `testdata/`, and so does the go
  tool, which makes `testdata/` the place for nested modules (chapters 15
  and 16 use this).
- Test files are identical in `exercises/` and `solutions/`, except where
  the test is the exercise (below).

An exercise that needs something installed goes into an extra pack. See
[extras.md](extras.md).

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
   more lines to set up the situation.
3. The code is broken in one place, and the break is the idea being
   taught. It shows up as a compile error or a failing test. Do not hide
   typos for the learner to find.
4. Names from real programs: ports, invoices, log lines, HTTP routes. Use the
   reserved `example.com` and `.invalid` domains for hosts.
5. The file is `gofmt`-clean as shipped.
6. The `Done when:` line states the behaviour the tests check, not the
   steps to get there. Name every exported function, variable and type the
   tests use; `verify done` fails if one is missing. The header's example
   must not be the fix with the names changed. Above about 40 words, make
   it a list with one short point per line: many learners read English as
   a second language.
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

## Wrong solutions

A test that passes the solution can still pass a wrong one. Before you call a
test done, write the shortest solution that misses the point, and see it fail.
Then keep it, so that a later edit cannot weaken the test:

```
solutions/<name>/testdata/wrong/<short-name>/   only the files that differ from the solution
```

- The first line says what is wrong: `// Wrong: <what>`, and a blank line
  before `package`. Leave out the exercise header.
- `verify wrong` lays the files over a temporary copy of the solution and runs
  the tests as for a learner, one at a time. `verify wrong 13_channels` or
  `verify wrong 13_channels/05_context_cancel` checks only those. It prints the
  message each one failed with. Read it: that has to be the intended reason.
- One that does not build is reported as BUILD, because the tests never ran.
  Where the lesson is that the compiler refuses the code, start the line with
  `// Wrong, must not compile: <what>`.
- Where a system cannot show the mistake, a line below the first says why:
  `// Not on darwin: <why>`. There it may pass. The name is the one of `GOOS`.
- Keep one per mistake a learner could plausibly make, not one per test row.

## Sound designs

A test can also refuse a correct solution, only because it is written another
way. Write a second one before you call a test done, and keep each one that
differs in its design, so that a later edit cannot make the test too strict:

```
solutions/<name>/testdata/sound/<short-name>/   only the files that differ from the solution
```

The first line of one file says how the design differs from our solution, with
a blank line before `package`:

```go
// Sound: counts in a map and sorts the keys at the end.

package votes
```

- `verify sound` lays the files over a temporary copy of the solution, vets it
  and runs the tests, one design at a time. `verify sound 07_maps` or
  `verify sound 07_maps/05_sort_by_value` checks only those. An exercise
  without sound designs passes.
- In a staged exercise a design has to pass every stage. One that stops earlier
  says so: `// Sound up to stage 2: <how it differs>`.
- When a design is refused, first ask whether the header promises what the test
  checks. If it does not, the test is too strict. If it does, the design is wrong.
- Never put one under `exercises/`. A learner must not see it before the pass.

## An exercise without code

In 10_errors/18_your_first_program and 29_on_your_own/03_from_an_empty_folder the learner
makes the whole program, in a folder of their own. The first one is small and gives the steps. Such an exercise has three files next to HINTS.md:

- `BRIEF.md` says what the program does and holds the `Done when:` line. `verify done`
  and `verify headers` read it like a header.
- `WHERE` holds the marker. The learner puts the path of their folder in its place.
  `watch` looks at that folder too, if it has a go.mod.
- The test builds the one main package in that folder, runs it as a process and looks
  at what it prints and leaves behind. It never reads the code. The runner calls it
  with `-count=1`, because Go repeats a passed result from its cache when only files
  outside the module have changed.
- Start the program with `ownprogram.Run` from `internal/ownprogram`. When it does not end within
  10 seconds, that ends it and all that it has started. A plain `exec.Command` leaves an endless
  loop running after the test. `ownprogram.Folder` reads `WHERE`.

Our solution is in `testdata/program`, and its `WHERE` names that folder. A sound
design brings its own `WHERE` and its own folder. The brief leaves the design open and
states every form that the test reads. The program has to be one that somebody would use.

## When the test is the exercise

In 14_testing and in a few later exercises, such as 21_ecosystem/01_testify and
25_instinct/03_break_it_first, the learner writes or fixes the test, so the
test files in `exercises/` and `solutions/` differ and the marker is in a
non-test file. 14_testing grades the learner's tests with a
`check_test.go`. It reruns them against broken copies of the code (built
with `//go:build mutantN` tags), and each broken copy must make the
learner's tests fail. Some checks also parse the learner's test file with
`go/ast` to confirm its structure, such as `for b.Loop()`.

## Judgement exercises

The idioms and instinct chapters check judgement as well as code, and so do
single exercises in other chapters. Each judgement exercise is checked by a
test or by the runner, never by notes the runner does not read.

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
  symptom; a judging exercise's hints cover the code, never the choice.
- **Recall.** Chapters 08 to 27 end with one or two exercises that bring back
  an earlier idea without naming it. [recall.md](recall.md) has the rules and
  the plan.
- **Predictions.** Put a `PREDICT.md` next to the code: a line or two of
  instructions, then one `## ` heading per question. The runner runs
  nothing while a heading has no text under it, and it keeps the first
  filled-in copy in `.golings/predictions/` to show next to later runs.
  End the file with the heading "Ready? Write yes below once your answers
  are final." (predict.Submit), word for word, also after a single question (`verify headers` looks), so an editor that saves as you type cannot
  lock in half a sentence; CHOOSE.md ends the same way. The solution's copy
  is filled in with the reference answers and a yes. The runner shows them next
  to the learner's once the tests pass, so each one says what really happens and
  why, in a few plain sentences.
- **Minimising.** The test proves the bug is still there across several
  inputs, so that hard-coding a result fails, and counts lines of code with
  `go/scanner` (25_instinct/01_minimise_repro has the helper).
- **Stages.** Stage 1 is the plain `_test.go` file. Stage N is
  `<name>_stageN_test.go`, starting with `//go:build stageN` and then a
  comment that gives the stage's instructions; the runner prints that
  comment when the stage opens, and again on each failed run if it has at most
  15 lines. When later work breaks an earlier stage, the runner says so and shows the
  comment of the stage the learner had reached, by the same rule. The runner tests stage N with the
  tags `stage2,...,stageN`. Put the reference code for every stage in
  `solutions/<path>/testdata/reference/stageN/`: the runner compares the
  learner's change per stage with the change between those copies. The
  last stage's copy is the same as the solution. Every stage holds the same
  files as the one before, plus any new ones, and a file that no stage changes
  can be left out of all of them. The tests of a stage are built only when that
  stage opens, so they may use names that the code of an earlier stage does not
  have. `verify stages` checks the opening comments and the files, and then runs
  the exercise with each reference copy in turn as a learner does: the copy of
  stage N has to pass stage N and open the next one.
  A file that the learner writes and that is not code, such as
  an `ANSWER`, comes from the solution.
- **A stage that one system cannot test.** Its tests call `t.Skip` there, and its
  opening comment has a line `// Skipped on windows: <why>`. The runner prints that
  when the exercise passes, because `go test` does not show it. Stage 1 has to fail as
  shipped on every system.
- **Cost is not a grade.** `testdata/reference/stageN/WHY.md`, from stage 2 on, says in
  one or two sentences why the reference's change was this size. It does not stand in the
  test file, because it gives the design away and the learner has that file open.
  The runner shows it with the reference's diff once the stage has passed, and tells the learner to
  ask people, not the runner, whether their design was good. Only stage an
  exercise where an early choice clearly makes later stages cheaper, and
  write the reference's stage 1 the way a careful developer would without
  knowing the later stages. Hindsight in the reference makes the
  comparison unfair. When the learner hands in a `result.bundle`, the runner
  compares nothing, and the stage needs no such file.
- **Speed and memory.** A staged exercise with a `Benchmark` function in its
  tests also gets a performance report. When a stage first passes, the
  runner runs the benchmarks on the learner's code and, through
  `go test -overlay`, on the reference copy for that stage. It reports the
  difference in coarse bands (about the same, about 2x) and keeps the
  result in `.golings/`. Add a benchmark only where the stages create a
  real tradeoff, such as `[]rune` allocating where byte slicing does not.

- **Choosing between designs.** A judging exercise has a `CHOOSE.md` and a
  `compare/` directory under its `solutions/<path>/`, so the answers are not beside
  the exercise. Once the tests pass, the runner shows `compare/a` and `compare/b` as
  A and B, in a random order it keeps in `.golings/choices/`. A file that is the
  same in both is shown once, or only by name when the learner has the same one.
  Both designs still need all their files on disk.
  `CHOOSE.md` is in the `PREDICT.md`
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

## Exercises without code to fix

In every other exercise something is broken, and a learner who has done two
hundred of them has learned that there is always a bug. Triage, review and
first-move exercises ask the question that comes before the fix: is anything
wrong here, and where would you look? They have no Go file, no test and no
marker. The learner answers in a Markdown file, and the runner compares the first
answers with `solutions/<path>/KEY.md`. Copy the format from these three:

| Kind | File | Model |
| --- | --- | --- |
| Triage: is each snippet fine, broken, or does it depend? | `TRIAGE.md` | 05_slices/10_triage_shop_tools |
| Review: comment on a pull request | `REVIEW.md`, `change.diff` | 10_errors/13_review_settings |
| First move: which check first, and what will it show? | `FIRST.md` | 13_channels/10_first_restart_every_week |

- **The key is proven.** A wrong key teaches a wrong instinct. Each triage case
  has a package `solutions/<path>/testdata/proof/cNN/` that holds the snippet
  line for line, with a test that passes when the key is right: for a broken
  snippet it asserts the wrong result. A review keeps the code in
  `testdata/before/` and `testdata/after/`, where `after` passes its own tests,
  and proves every problem and every fine line in `testdata/proof/`.
- **`change.diff` is generated** with `go run ./cmd/golings render <name>`.
- **25% to 45% of the cases are fine**, and some of those look wrong. In a review
  at least one line looks odd and is fine. A learner who flags everything has to
  lose points.
- **The titles, the text and the hints give nothing away.** The text above a
  snippet states what it is for, where its input comes from and what is promised,
  so that the verdict follows from facts and not from guessing what the author
  had in mind. For "depends", leave out
  the one fact that decides it, and state the others. For "broken", state the fact
  that makes the failure happen, unless the code fails every time. The runner asks a
  learner who said "broken" to a "depends" for exactly that sentence.
- **Only earlier chapters.** A learner must be able to judge each case with what
  they have met so far.
- **The explanation is the lesson.** Say what gave it away, what would make the
  opposite answer right, and how the real thing looks messier. Use the numbers of
  the case, not general advice.
- **No pattern to guess.** Vary the number of "depends" from 0 to 3 from set to set.
  Put pairs of cases that differ in a few characters into a set, some cases
  apart, and do not let the second one always flip the verdict. No phrase may
  stand with one verdict only: "you have not seen its code" belongs above some
  fine and broken cases too.
- **A proof never needs luck.** Hold the goroutines between the two steps with a
  channel, or use `testing/synctest`, so that the proof also passes with
  `GOMAXPROCS=1`.
- **Each case stands alone**, because `drill` shows it alone. Never refer to
  another case by its number.
- **`KEY.md` is read by the runner.** Its headings are `## 3` in a triage,
  `## stock.go:50` or `## stock.go:61-63` in a review, and `## a`, `## cause 1` and
  `## order` in a first move. The fields stand right below the heading, one per line,
  as `name: value`. Write the values bare, without braces, quotes or backticks:

  ```text
  ## stock.go:50
  kind: problem
  also: 48, 61-63, reminders.go:31-32
  cue: weak-test
  ```

  `verify judgement` names the file, the line and each entry that it cannot read.
- **A fair comment is not a miss.** In a review key, `also: 50, 61-63` adds lines that
  count for an entry, and `also: 50, reminders.go:31-32` adds lines in another file of
  the change. Use that when the problem is in one file and its cause in another, such as
  a test that defends a mistake in the code. `verify judgement` refuses a file that
  `change.diff` does not show and a line beyond the end. `kind: extra` holds a remark
  worth making that is not one of the planted problems. `kind: style` is for what is
  true and not worth a comment.
  A line may stand under several problems. A comment there counts for one of them,
  and the runner lists the others as "to check". No line may belong to a problem and
  to a fine entry.
- **Causes in a first move are all plausible**, and the key says which evidence
  rules each one out. Checks have a price. A check that finds the answer at fifty
  times the cost is listed, and the key says what it would have cost.
- **Every case has a cue** from [instincts.md](instincts.md). Add the exercise to
  the cue's row. Each cue needs four exercises in three chapters.
- They go near the end of a chapter, after its mixed exercise and before its recall
  exercises, but not right after an exercise on the same idea.

`verify judgement` checks these sizes:

| Kind | What the runner wants |
| --- | --- |
| Triage | 8 to 12 cases, each with 3 to 25 lines of code |
| Review | at least 2 problems and 1 fine entry |
| First move | 5 checks with a cost, and at least 4 causes, one of them right |
| Drill bank | 4 to 12 cases, otherwise like a triage |

An explanation has at least 100 bytes. Every file has a `## Next time` section,
where the learner writes a line for each cue they missed, and it ships without
answers.

`drills/<chapter>/` holds more triage cases in the same format, without the
answer fields, with `TRIAGE.md`, `KEY.md` and `testdata/proof/` side by side.
`drill` asks them once the chapter is finished, so the learner meets them without
a label. Vary the number of fine, broken and "depends" cases from bank to bank,
and mix at least three cues in each. A drill does not count for a cue's row.
One session may ask two cases with the same cue, in any order, so a key explains its
own case and never states the rule that solves another case with that cue.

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

- The row for a chapter in `guides/chapters.md` understates it: say what the exercises
  touch, in one line, and nothing that a learner could not confirm afterwards.
- Exercises go from easy to hard. The first one is nearly solved.
- At least one exercise on a mistake people often make, such as writing to
  a nil map.
- After the exercises on one idea comes `NN_mixed_<topic>`, which needs this
  chapter and at least one earlier one. Exercises on judgement follow it, and
  from chapter 08 to 27 a recall exercise comes last.
- A new exercise never takes a number that is in use. When you renumber one, do it
  in `exercises/` and `solutions/` in one step, and update
  [instincts.md](instincts.md) and [recall.md](recall.md).
- The chapter latest_stdlib follows its own rotation rule:
  [latest-stdlib.md](latest-stdlib.md).
- 29_on_your_own comes last and has no mixed and no recall exercise. No list, guide
  or README says more about 29_on_your_own/01_last_searches than its change request
  does. What a learner has to notice there is the exercise.

## Checking it

Say once in your clone that you change the course. Then git checks each commit and its
message, and refuses those that do not fit:

```
git config golings.author true && lefthook install
```

```
go run ./cmd/golings verify shipped     # every exercise fails and has its marker
go run ./cmd/golings verify solutions   # every solution passes
go run ./cmd/golings verify done        # each Done when line names what the tests use
go run ./cmd/golings verify hints       # every exercise has 2 to 4 hints
go run ./cmd/golings verify compare     # designs pass the tests, changed designs pass the change's
go run ./cmd/golings verify headers     # solution headers match the exercise headers, and PREDICT.md ends as it should
go run ./cmd/golings verify stages      # stages have instructions, and each reference passes its stage
go run ./cmd/golings verify wrong       # the tests reject every stored wrong solution
go run ./cmd/golings verify sound       # the tests accept every stored sound design
go run ./cmd/golings verify judgement   # keys are proven, and every cue keeps coming back
go run ./cmd/golings verify paths       # every exercise named in a text exists
```

All of them also take a chapter or an exercise, such as
`verify judgement 18_http_server`. The cue table is only checked without one.

`verify paths` reads the guides, the READMEs, the comments in code and every
document of an exercise, and looks for names such as `03_loops/02_range_int`,
`03_loops/02` and `02_range_int`. A name alone must belong to the same chapter, or
to one that the same line names. Write such a name when you mean another
exercise. The check does not see "exercise 02" or "chapter 03", and it cannot
know whether an exercise that exists is the one you mean. After you renumber a
chapter, read those yourself.

Read the failure of a new exercise before you call it done, and check that
it fails for the reason its `Done when:` line implies.

## Definition of done

The commands above check what a machine can see. An exercise is done when all of
this is true as well:

1. **One idea.** You can say in one sentence what the learner can do afterwards,
   and no other exercise already teaches it.
2. **Nothing assumed.** Every name, form and word that the learner needs was
   shown in an earlier exercise, or is in this header, the chapter README or a
   hint. Ask of each step: where did the course tell me this?
3. **Nothing hidden.** `Done when` states everything the tests demand,
   including an exact message or form.
4. **The likely mistake was tried.** You ran the most natural wrong answer. The
   failure names its cause, and the answer is stored under `wrong/`.
5. **The hints work.** Followed literally and in order, they lead to a passing
   test. No early hint, message or stage gives a later one away.
6. **Other good answers pass.** The tests check behaviour, not your way of
   writing it. If there is a second sound design, it is stored under `sound/`.
7. **Somebody else solved it.** A person who did not write it got through with
   the text and the hints alone, and what stopped them is fixed.

A chapter is done when its exercises are, when they build on each other in order,
and when all the checks above pass for the whole repo.
