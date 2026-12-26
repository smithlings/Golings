# Using golings

Open the `.go` file in the folder that `watch` names and read the comment at the top. It
says what is wrong and when you are done. The file that ends in `_test.go` is the test.

## Commands

Each one goes after `go run ./cmd/golings`:

| Command | What it does |
| --- | --- |
| `watch` | starts at the first open exercise |
| `watch <name>` | starts at a chapter or an exercise and skips what is before it |
| `list` | shows which exercises are done. It tests only those without the line `I AM NOT DONE` |
| `run <name>` | checks one exercise |
| `hint <name>` | shows the next hint for an exercise, one more each time |
| `drill` | asks five quick cases mixed from the chapters you finished |
| `verify` | checks every exercise once |
| `extras` | shows the [extra packs](extras.md) |

A part of the name is enough if only one exercise has it: `run nil_map` works like
`run 07_maps/02_nil_map`. After an exercise that is not done yet, `go run` adds the line
`exit status 1`. That is normal.

To skip an exercise or a chapter, stop `watch` with Ctrl+C and name the place to go on from:
`go run ./cmd/golings watch 04_functions`.

## Predictions and stages

With a `PREDICT.md`, nothing runs until you answer its questions and write `yes` under the
last one. Once the tests pass, the runner shows our answers next to yours.

A staged exercise adds tests one stage at a time. The runner prints what each stage cost you
next to what it cost our solution.

Your predictions and the code from each stage are kept in `.golings/`, which git ignores.

## Checks on how the code is written

Some exercises, from `01_basics/02` on, also read your source. A correct solution written
another way can fail those checks. When that happens the check is wrong, not you, and we are
sorry for the trouble: this is hard to grade by machine. Comment out your version, copy ours
from `solutions/`, and compare the two.

## Exercises without code to fix

If something is broken in every exercise, you learn that there is always a bug. In these
three kinds there may be none. You write your answers in a Markdown file, and the runner
compares them with a key.

- Triage (`TRIAGE.md`): several short pieces of code. Is each one fine, broken, or does it
  depend on something you cannot see? You also say how sure you are.
- Review (`REVIEW.md`): a pull request in `change.diff`. Comment on the lines that need a
  change and leave the rest alone.
- First move (`FIRST.md`): a report of a problem and a list of checks with their prices. Say
  what you expect a check to show, choose it, and read the result, until you can name the
  cause.

Your first answers count, and a wrong one does not stop you. For each warning sign you
missed, you write down what you will check next time. `drill` asks about those first.
