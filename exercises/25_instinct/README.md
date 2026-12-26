# Instinct: predicting, isolating, and paying for a design

Knowing the language does not tell you where a bug is, or what a change
will cost. This chapter trains those judgements, and the runner checks
each one.

- **Predict first.** Exercises with a `PREDICT.md` ask what you expect
  before anything runs. The runner keeps your first answer in
  `.golings/predictions/`. A wrong prediction is useful: it shows where
  your picture of the code differs from the code.
- **Shrink a failure.** Deleting code while the bug stays alive finds the
  cause faster than reading for it, and it leaves a reproduction you can
  hand to someone else. This is delta debugging done by hand.
- **Stages.** Some exercises grow in stages, like a feature after it ships.
  The runner shows each stage once the one before it passes. It records
  your code at each stage and prints what each stage cost you, next to
  what it cost the reference. A design that makes the next change cheap
  is usually the better design, even when both pass today.
- **Break it first.** Find an input the code gets wrong before you fix
  it, and keep it as a test. A fuzzer does the same search for you: `go
  test -fuzz` saves what it finds under `testdata/fuzz/`, and plain `go
  test` replays it from then on.
- **Say what must be true.** An example says what one input gives. A property
  says what holds for every input, so a fuzzer can choose the inputs. One
  property is seldom enough: ask which wrong code would still get past it.
- **Parts that disagree.** A cache and a renderer that share a slice,
  two layers that both retry, a snapshot that copies a map but still
  shares what the map points to. Each part passes its own tests. Test
  them joined, and run with `-race`.
- **Start from a ticket.** One exercise gives you an incident report and
  a small service instead of a named idea. The bugs come from earlier
  chapters, and finding which ones is the exercise.
- **Keep a log.** On a long hunt, write the hypothesis, the test and the
  result before the next change. Compare yours with the reference log.
- **Triage and first moves.** Two exercises have no code to fix. In one you
  decide which pieces of code are fine, broken or impossible to judge from
  what you see. In the other you choose which check to run first, and each
  check has a price.
- **Blast radius.** Before changing a package, list what imports it,
  directly, through others, in tests and for side effects. `go list`
  prints the import graph.

## What this chapter cannot do

The exercises here can name these habits, and most of them show a habit only
once. Triage, reviews and first moves come back in other chapters, and `go
run ./cmd/golings drill` repeats their cases. That helps, but it is not yet
instinct. Instinct comes from repetition on code you care about,
where nobody has set the bug up for you and the tests were not written to
point at it. Finish golings, then build something real: a tool you use, a
small web app, a library someone else depends on. Hit your own bugs there
and use these habits on them.

I may or may not create a Debuglings in the future, because I believe this
is a skill worth teaching way beyond minor syntax.

Further reading: Andreas Zeller, *Why Programs Fail*, the chapter
"Simplifying Problems", and Simon Tatham,
[How to Report Bugs Effectively](https://www.chiark.greenend.org.uk/~sgtatham/bugs.html),
[Go Fuzzing](https://go.dev/doc/security/fuzz/), and
[Data Race Detector](https://go.dev/doc/articles/race_detector).
