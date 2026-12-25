# golings

Small broken Go programs that you fix one at a time. Each one is about one
idea and is checked by `go test`. The early chapters go through the basics of
the language, and the later ones give a first look at a few things around it,
such as HTTP, databases and testing. In between, some exercises have nothing
to fix: you read code and decide whether anything is wrong with it.

There are 384 exercises. Some take a few minutes and some an evening, and nobody has to do
all of them. Leaving one out is fine: go on with the next, and come back or not. After
chapter 03 you have met enough Go for a small program that reads lines, checks them and says
what is wrong with one. It helps to have programmed a little in another language.

When you have what it [needs](#requirements), this is the start.
[Getting started](guides/getting-started.md) has every step for a new computer.

```
git clone https://github.com/smithlings/golings && cd golings
go run ./cmd/golings watch
```

## About golings

golings lets you practise what a test can check: syntax, a small part of the
standard library, and some of Go's idioms. It does not teach most of what
makes someone good at Go. Taste, judgement about API design, knowing when an
abstraction is worth its cost, reading a codebase you did not write, and
debugging something that only breaks under real load are all things a green
test cannot show you, and I have not found a way to grade them by machine.
The judgement chapters (22 to 25) and the exercises
[without code to fix](#exercises-without-code-to-fix), from chapter 02 on, are my
attempt to get closer, on small cases. They cannot tell you how good your judgement
is on a real codebase.

So this project will fail to teach a lot of what I wish it could. I hope to work on a way
to assess the reasons that the judging exercises ask for (the runner cannot tell a sound one
from an empty one), more practice in reading other people's code, and clearer ways to
show that a solution is good and not just passing. I cannot promise when, or that I
will get all of them right, and some may never be checkable by a runner at all.

Please do not read `list` as a measure of how much you know. A finished chapter means the
tests passed, not that you understand the idea well enough to use it on a problem nobody has
written an exercise for. [Not included](#not-included) says the same more bluntly.

What I hope most is that you enjoy the process: the small moment when a
failing test turns green, or when a bit of Go you did not know makes a
function shorter. If you finish with a few of those, and then start a
program of your own, golings has done its job.

## Requirements

[Getting started](guides/getting-started.md) has every step, from installing Go to the first
solved exercise, for Linux, macOS and Windows. In short, you need:

- git.
- Go 1.27 or later. An older `go`, from 1.21 on, should download 1.27 by itself, says
  [its documentation](https://go.dev/doc/toolchain). We have not tried that.
- On Linux and Windows a C compiler, because the runner uses `go test -race`. On Windows
  that means a MinGW-w64 gcc on PATH, for example from MSYS2.
- About 1 GB of disk space, and the internet for the first download and for the libraries
  of chapters 19, 21, 23 and 27.

## Usage

`watch` opens the first unfinished exercise and re-checks it every time you
save. Open the `.go` file in the folder it names, not the one that ends in
`_test.go`, and read the comment at the top. It says what is wrong and when you
are done, and in the early chapters it has a TODO list. When the test passes,
delete the `// I AM NOT DONE` line and `watch` moves on.

To leave an exercise out, or a whole chapter, stop `watch` with Ctrl+C and give it the
place where you want to go on: `go run ./cmd/golings watch 04_functions`. Without a name it begins
at the first open exercise again.

Other commands, each after `go run ./cmd/golings`:

| Command | What it does |
| --- | --- |
| `watch <name>` | goes on from a chapter or an exercise, and leaves out what is before it |
| `list` | shows which exercises are done. It tests only those without the line `I AM NOT DONE` |
| `run <name>` | checks one exercise |
| `hint <name>` | shows the next hint for an exercise, one more each time |
| `drill` | asks five quick cases mixed from the chapters you finished |
| `verify` | checks every exercise once |
| `extras` | shows the [extra packs](#extra-packs) |

A part of the name is enough if only one exercise has it: `run nil_map`
works like `run 07_maps/02_nil_map`. After an exercise that is not done yet,
`go run` adds the line `exit status 1`. That is normal and not a crash.

To look at a value while your code runs, print it with `fmt.Println`. The runner shows it as
long as the test fails.

The answers are in `solutions/`, with the same paths. Look there after you
have a passing answer, to compare your answer with ours.

Some exercises, from `01_basics/06` on, ask more of you than a passing test. With
a `PREDICT.md`, nothing runs until you answer its questions and write `yes`
under the last one, so a half-typed answer is never kept. Once the
tests pass, the runner shows our answers next to your first ones. A staged
exercise adds tests one stage at a time, and the runner prints what each
stage cost you next to what it cost the reference solution. The runner
keeps your first predictions and the code from each stage in `.golings/`,
which git ignores.

Some exercises, from `01_basics/02` on, also check how your code is written, by
reading the source. Code rarely has only one right answer, and a correct solution
written another way can fail those checks. When that happens the check is
wrong, not you, and we are sorry for the trouble: this is hard to grade by
machine. Comment out your version, copy ours from `solutions/`, and compare
the two. Seeing what we were going for, and where you disagree, is part of
the lesson.

### Exercises without code to fix

If something is broken in every exercise, you learn that there is always a
bug. These three kinds ask what comes before the fix. You write your answers
in a Markdown file, and the runner compares them with a key:

- **Triage** (`TRIAGE.md`): several short pieces of code. Is each one fine,
  broken, or does it depend on something you cannot see? You also say how
  sure you are.
- **Review** (`REVIEW.md`): a pull request in `change.diff`. Comment on the
  lines that need a change and leave the rest alone.
- **First move** (`FIRST.md`): a message about something that goes wrong,
  and a list of checks with their prices. Say what you expect a check to
  show, choose it, and read what it returns, until you can name the cause.

Your first answers count, and a wrong one does not stop you. For each warning
sign you missed, you write down what you will check next time. `drill` brings
the ones you missed back first. It takes a few minutes, so it is a good way
to start a session.

## Chapters

Each chapter is a few small exercises on its subject, and no more than a
start. You will need other sources for the rest.

| Chapter | A first look at |
| --- | --- |
| 01_basics | variables, constants, strings, conversions |
| 02_decisions | if and switch |
| 03_loops | for, range, labels |
| 04_functions | several results, pointers, closures, defer |
| 05_slices | how slices share memory, sorting, nil and empty |
| 06_structs | copies, methods, constructors, embedding |
| 07_maps | missing keys, nil maps, sorted keys, sets |
| 08_json | tags, decoding, missing fields |
| 09_interfaces | small interfaces, type switches, the nil that is not nil |
| 10_errors | returning, wrapping and checking errors, and a small program of your own |
| 11_generics | type parameters, constraints, iterators |
| 12_goroutines | WaitGroup, Mutex, atomics |
| 13_channels | select, context, worker pools, leaks |
| 14_testing | table tests, helpers, tests that depend on time |
| 15_packages_modules | names, internal packages, build constraints |
| 16_project_layout | where files go, when to stay flat, configuration at startup |
| 17_http_client | status codes, timeouts, reading answers, following pages |
| 18_http_server | routes, JSON responses, middleware, shutdown, idempotency keys |
| 19_databases | a little SQL from Go, with SQLite, and changing a table that is in use |
| 20_stdlib_modern | a few newer packages, such as slog and embed |
| 21_ecosystem | six libraries that many projects use, and JSON Schema and OpenAPI |
| 22_library_design | small APIs, options, not breaking callers |
| 23_web_app | templates, forms, session cookies, a file upload |
| 24_idioms | some habits from other languages, rewritten in Go |
| 25_instinct | predicting, shrinking a bug, writing a property, refactoring in stages |
| 26_tooling | go vet, pprof, the race detector, a little git |
| 27_beyond_rest | a little gRPC, GraphQL with a limit for expensive queries, and server-sent events, and when plain REST is enough |
| 28_latest_stdlib | some of what is new in Go 1.27 |
| 29_on_your_own | three tasks with less help than the others |

Chapters 01, 10, 12, 13, 16, 17, 19 and 21 to 29 each have a README with more background.

## Extra packs

Most packs need something installed, so each one is off until you set it up. `extras` shows
what each one teaches and needs:

- `tracing`: three exercises for after chapter 18. Spans, one request through two services, and
  what never belongs in a trace. It needs only Go modules. No service runs, and nothing is sent anywhere.
- `deploy`: three exercises for after chapter 18. Secrets from outside, "alive" and "ready", and an end without lost
  work. It needs only Go. Its README shows a Dockerfile that nobody has built yet.
- `postgres`: five exercises for after chapter 19. A move from SQLite, bad rows in one
  transaction, isolation, changing a busy table, and reading a query plan.

`go run ./cmd/golings setup postgres` shows each step with its command and asks before
it does anything. `setup postgres --remove` undoes it. `postgres` starts a server of its own and
leaves other databases alone. It uses the Postgres programs, or a container. Only the
programs were tested, with Postgres 17 on Linux.

## Not included

- Setting up an editor. [This list](https://go.dev/doc/editors) has some with good support for Go.
- A guided course. The exercises assume you read the comment at the top of
  each file, and the [Go tour](https://go.dev/tour) or a book alongside.
- A full introduction to HTTP or SQL. The READMEs of chapters 17 and 19 give
  only the words you need for the exercises.
- unsafe, cgo, reflection and assembly.
- Code for production. Nothing in `exercises/` or `solutions/` is meant for that: the
  logins, the rate limiters and the like show one idea and leave out the rest.
- Instinct, at least not all of it. The triage, review and first-move
  exercises bring the same warning signs back in several chapters, and
  `drill` repeats them after that. This is a start, on small cases that
  somebody prepared for you. The rest comes from practice. Build something
  of your own alongside and after golings: that is where the habits stick. I
  may or may not create a Debuglings in the future, because I believe this
  is a skill worth teaching way beyond minor syntax.

## After the course

Nearly every exercise here gave you a folder that was already set up. Two do not. In
`10_errors/18_your_first_program` you make a small program, and the text gives you the
steps. The last one, `29_on_your_own/03_from_an_empty_folder`, says only what a program
has to do, and you make the folder, the files and the names without help. Take an evening
or two for it.

After that, pick a small program that you would use yourself, and start it in
the same way. Nobody wrote a "Done when" for that one. Deciding it is part of
the work.

## Staying up to date

golings changes often. Pull before you start a session:

```
git pull --rebase --autostash
```

`--autostash` sets your edited exercise files aside for the pull and puts
them back after. Without it, git refuses to rebase while they have changes.
[Getting started](guides/getting-started.md#6-get-updates) says what to do when git
reports a conflict, how to keep your answers in commits, and how to start an exercise again.

If you use [lefthook](https://github.com/evilmartians/lefthook)
(`lefthook install`), it checks for you. After a checkout or merge it prints
a line when your branch is behind its upstream, and it refuses a push from a
branch that is behind. It only fetches: it never pulls or changes your
files, and offline it does nothing. To push anyway, use
`git push --no-verify` or `LEFTHOOK_EXCLUDE=behind git push`. The checks before
a commit are for people who change the course, and stay off for you.

## Known quirks

- Most of the exercises are new, and no learner has worked through those yet. They were
  tested by their authors and by programs. If one stops you, the fault may be ours.
- This version has only been run on Linux. macOS, Windows, the checks on GitHub and the
  git hooks are untested. On Windows, use Git Bash or WSL if the runner misbehaves in
  PowerShell. The git hooks in lefthook.yml are POSIX shell, so they need Git for
  Windows or WSL.
- An exercise that gets a new number starts without your saved hints and predictions.
- `go build ./...`, `go vet ./...` and your editor report errors under
  `exercises/`. They are the exercises. Use the runner, which builds one
  exercise at a time.
- The very first check builds part of the standard library. That took 45 seconds here.
  After that, the first check of each exercise takes about a second while `-race`
  builds it. The first exercise in 19_databases takes longer, because it
  compiles the pure-Go SQLite driver. The first one in 27_beyond_rest is
  slow too, because of the gRPC library.
- 29_on_your_own/02 and 03 start a program many times. That can take half a
  minute or more on a slow computer.
- 14_testing/04_temp_dir leaves a `report-test*` directory in your temp
  directory every time it runs unsolved. That is the bug it teaches. Delete
  them once you have solved it.
- 26_tooling/07_find_regression, 13_split_the_change and 14_keep_both_sides
  need git. 26_tooling/01_lost_hits fails `go vet` as shipped, on purpose.
- 26_tooling/03_slow_report runs on Go 1.27.5 only, because its answer depends on the
  release. With a newer Go, run
  `GOTOOLCHAIN=go1.27.5 go run ./cmd/golings watch`.

## Guides

- [Getting started](guides/getting-started.md): installing, the first exercise, updates,
  starting again, and what common messages mean.
- [Instincts: the warning signs that keep coming back](guides/instincts.md).
  Read it after you have done a few triage exercises, because it gives away
  what they are about.
- [How Go runs your code](guides/how-go-runs-your-code.md): when one goroutine sees what another
  one wrote, how goroutines share the processors, and what goes on the heap. For the time after
  chapter 13.
- [Writing an exercise](guides/writing-exercises.md). It also covers the
  commands for authors, such as `verify judgement`, `verify wrong` and
  `render`.
- [Extra packs](guides/extras.md): the commands in detail, and how to add a pack
- [Recall exercises](guides/recall.md), which names the ideas they bring back
- [The latest_stdlib chapter and its rotation](guides/latest-stdlib.md)
- [Credits and further reading](CREDITS.md)

## Licence

MIT. See [LICENSE](LICENSE).

## Lore

The name and the format come from [rustlings](https://github.com/rust-lang/rustlings).

This started as something for my friends and I to play and learn go. Some of us have been using it prior to major std lib changes like `slices` came out.
