# Instinct: predicting, isolating, and paying for a design

Knowing the language does not tell you where a bug is, or what a change
will cost. This chapter trains those judgements, and the runner checks
each one, so none of it depends on notes you might not keep.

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

Further reading: Andreas Zeller, *Why Programs Fail*, the chapter
"Simplifying Problems", and Simon Tatham,
[How to Report Bugs Effectively](https://www.chiark.greenend.org.uk/~sgtatham/bugs.html).
