# From an empty folder

This exercise gives you no code. You make a folder, choose the files, the packages and the
names, and build a program from nothing. A test then runs your program and looks at what it
prints. It never looks at your code.

## The program

Some friends travel together. One pays for the boat, another for the food, and at the end
nobody knows who owes what. One of them keeps the list on a laptop, with a program that you
write. Call it what you like. Here it is `trip`:

```
$ trip friend Ana
$ trip friend Ben
$ trip friend Zoë
$ trip paid Ana 90 boat
$ trip paid Ben 12.50 "bread and cheese"
$ trip list
Ana   90.00  boat
Ben   12.50  bread and cheese
$ trip settle
Ben pays Ana 21.66
Zoë pays Ana 34.17
```

- `friend NAME` puts a friend on the list. A name is one word.
- `paid NAME AMOUNT WHAT` notes that this friend paid for something that all share. The
  amount is written as `90`, `12.5` or `12.50`, from 0.01 to 10000. `WHAT` is one line of text, and it
  may hold a tab, a comma or any other sign.
- `list` prints the expenses, one per line, in the order in which they were added. Each line
  has the name, the amount as `10000.00`, and what it was for. How the line looks otherwise is
  up to you.
- `undo` takes back the last expense. The friends stay, also those who came after it.
- `settle` prints who has to pay whom, one payment per line, as `Ben pays Ana 21.66`. It
  prints `All even` when nobody has to pay. All friends on the list share every expense
  equally, also those who came later. A cent that is left over may go to somebody else than here: 21.67
  and 34.16 is right as well.

Every command is a new run of the program, so it has to remember the list in between. It
keeps its files in the folder in which it is started. Another folder is another journey.

## Where to start

1. Make a folder outside this repo. In it, run `git init` and `go mod init example.com/trip`.
2. Write the path of your folder into `WHERE`, in place of the two lines there: `pwd` prints
   it, or `pwd -W` in Git Bash on Windows. Now
   `go run ./cmd/golings run 29_on_your_own/03_from_an_empty_folder` tests your program,
   and `watch` does it each time you save.
3. Get the smallest useful thing to work, commit it, and take the next.

The module has exactly one `main` package, in any folder. You may use other modules, and you
do not need any. Write tests of your own as well: the test here only sees the outside, and it
cannot tell you which function is wrong. It does not run your tests. `go test ./...` in your
folder does.

It is bigger than the other exercises, so do not plan to finish it in one go. When it
works, show the code to somebody who writes Go. That is the one thing no test here can do.

## Done when

Done when: the program does what stands above, and

- `settle` prints at most one payment fewer than there are friends. Nobody pays themselves, and
  no payment is 0.00.
- After these payments, what each friend has spent is less than one cent away from an equal
  share.
- When it cannot do what it was asked, it prints the reason to stderr and nothing to stdout,
  exits with a code other than 0, and leaves the list as it was. The reason is a sentence for a
  person, not a stack trace, and it has the name or the amount that is wrong. That is so for
  - a command that does not exist, or none, or one with too few or too many arguments,
  - a name that is empty, or has a space, a tab or a line break in it,
  - a friend who is on the list already, or a payer who is not,
  - an amount in another form or out of range, such as `-3`, `+3`, `0`, `.5`, `5.`, `1.234`, `1e3` or
    `12,50`,
  - a `WHAT` that is empty or has a line break in it,
  - `undo` without an expense,
  - a list that cannot be saved, for example because nobody may write in the folder, or because
    the disk is full in the middle of it. `list` and `settle` save nothing, so they still work.
- When it can, it exits with 0. `friend`, `paid` and `undo` may print what they like. `list`
  prints nothing when there are no expenses.
- When its files hold something that it did not write, every command refuses, as above, and
  leaves the files alone. That is also so for text after its own, and for JSON of another
  program. The reason has the name of the file.
