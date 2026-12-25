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
| one change does two things | `git add -p` | the same in every language |
| a commit that others have was wrong | `git revert` | the same in every language |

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
go tool pprof -top -diff_base cpu.out after.out # what a fix changed

go test -race ./...                             # fails any test where a race happens

gofmt -r 'PATTERN -> REPLACEMENT' -l ./dir         # -l lists, -w writes
go fix ./...                                    # applies the fixes the fix tool suggests, such as modernising old APIs

git bisect start BAD GOOD
git bisect run sh -c 'go build -o /tmp/app . || exit 125; /tmp/app ARGS | grep -q WANT'
git bisect reset
```

## Git, from the first commit

Exercises 13 and 14 work with git. You need no account and no server for them.

| Word | What it means |
| --- | --- |
| repository, repo | a folder whose history git keeps, in a hidden folder `.git` |
| commit | one saved step, with a hash (its name), an author and a message |
| message | says what the commit does. Its first line is the subject, which short lists show |
| staged | chosen for the next commit. `git add` stages, `git commit` saves what is staged |
| branch | a line of commits with a name. `main` is the usual first one |
| `HEAD` | the commit you are on. `HEAD~1` is the one before it |
| clone | a copy of a repo with its whole history |
| `origin` | the place a clone came from. `origin/students` is its branch `students` |
| merge | brings the commits of another branch into yours |
| conflict | both branches changed the same lines, so you have to say what they become |
| revert | a new commit that does the opposite of an older one |
| bundle | a whole repo in one file. The exercises use it to give you a history, and to get yours |

```
git status                    # what is changed, what is staged, and what you can do next
git diff                      # what is changed and not staged
git diff --staged             # what the next commit will have
git add main.go               # stage a whole file
git add -p main.go            # stage parts of it: y takes a piece, n leaves it, q stops
git restore --staged main.go  # take it out again; the file keeps your change
git commit -m "Say what it does"
git log --oneline             # the commits, newest first
git show HASH                 # what one commit changed
git revert --no-edit HASH     # take one back with a new commit
git merge origin/students     # bring in a branch
git merge --abort             # stop in the middle of a conflict; all is as before
```

**A long text fills the screen** after `git diff` or `git log`, with a `:` at the bottom:
the space bar shows more, and `q` closes it.

**`git add -p` asks about one piece after the other.** Git calls a piece a hunk. Answer `y`,
`n` or `q`, each with Enter. `?` explains the other letters, but you do not need them here.
It does not ask about a new file: stage that with plain `git add`. Afterwards `git status`
can list one file as staged and as not staged, and that is right, because it has pieces of
both kinds. If you read "Your edited hunk does not apply", answer `n`, and git asks about
the piece again.

**A conflict** stops `git merge`. Git has written both versions into the file:

```
<<<<<<< HEAD
the lines as your branch has them
=======
the lines as the other branch has them
>>>>>>> origin/students
```

Write the text you want in their place, and delete the three marks. Then `git add` the file
and `git commit`. Without the `add`, commit stops and speaks of "unmerged files".

**An editor opens** when you leave out `-m`, or `--no-edit` after revert and merge. Git
wants a message. Often one is there already, and you only have to save and close:

- `GNU nano` at the top: write, then press Ctrl+O, Enter, Ctrl+X.
- Otherwise it is probably vi: press `i`, write, press Esc, type `:wq` and press Enter.

Git ignores the lines that begin with `#`. If the message is empty, no commit is made.

**You can ignore** the hints about the name `master` when you clone, the advice to use
`git push`, and all the lines with `#` in the message of a merge.

**Everything went wrong:** go back to the course's folder and delete the clone, with
`rm -rf /tmp/dishes` in exercise 13 and `rm -rf /tmp/minigolf` in exercise 14. Then begin
again with the first command in `doc.go`. Nothing in the course's folder depends on the clone.

### Lose a commit and get it back

Try this once in the clone of exercise 13, after you have handed it in. In exercise 14 the
last commit is a merge, and going back from it takes several commits away.

```
git log --oneline             # look at the subject of the first line
git reset --hard HEAD~1       # go back one commit
git log --oneline             # that commit is gone
git reflog                    # every commit you have been on, newest first
git reset --hard 'HEAD@{1}'   # go to where you were one step ago
git log --oneline             # and it is back
```

Git keeps lost commits for some weeks. It cannot bring back changes that were never in a
commit, and `reset --hard` throws those away too.

## Rules the exercises drill

1. Run `go vet` before you read code for a bug. `go test` runs only a few
   of its checks; `copylocks`, for one, needs a full `go vet`.
2. Coverage tells you what is not tested, never what is. A line can run
   without any assertion that would notice it breaking.
3. Profile before you optimise, and read flat and cum separately. The code
   that looks expensive is often not where the time goes.
   Then profile again: a fix you did not measure is a guess too.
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
9. One commit does one thing, and the program builds after it. Then somebody
   can take that thing alone, or take it back alone.
10. A commit that others have stays. Take it back with a new one.
11. In a conflict, ask what each side wanted. The right text is often in
    neither of them.

Further reading: [cmd/vet](https://pkg.go.dev/cmd/vet),
[The cover story](https://go.dev/blog/cover),
[Profiling Go programs](https://go.dev/blog/pprof),
[Data race detector](https://go.dev/doc/articles/race_detector),
[gofmt](https://pkg.go.dev/cmd/gofmt),
[go/ast](https://pkg.go.dev/go/ast), the
[go/types tutorial](https://github.com/golang/example/tree/master/gotypes),
[git bisect](https://git-scm.com/docs/git-bisect), and the first three
chapters of [Pro Git](https://git-scm.com/book/en/v2).
