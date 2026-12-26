# Getting started

From a computer without Go to your first solved exercise, and what to do when something goes
wrong. You type the commands in a terminal: "Terminal" on Linux and macOS, "Git Bash" on Windows,
which comes with git.

The commands were run on Linux (Debian 13) with an empty home folder, except those that install or remove a
program. **Nobody has tried this version on macOS or Windows yet.** The steps for those two come from the
official pages linked below.

## 1. What you need

Three programs. These commands show whether you have them, with the answers from our computer:

```
$ git --version
git version 2.47.3
$ go version
go version go1.27.5 linux/amd64
$ gcc --version
gcc (Debian 14.2.0-19) 14.2.0
```

Other numbers are fine, but Go has to be 1.21 or later. A Go older than 1.27 downloads the right
version by itself the first time, says [its documentation](https://go.dev/doc/toolchain). We have not tried
that. `command not found` means that the program is missing.

- **git** brings the course to your computer, and later its updates.
- **Go** runs your code and the tests.
- **gcc** is a compiler for the language C. You write no C. The tests run with Go's race detector, which
  finds mistakes between parts of a program that run at the same time, and it needs a C compiler. On macOS
  it needs none, says [its documentation](https://go.dev/doc/articles/race_detector#Requirements).

You also need about 1 GB of free disk space, and the internet for the downloads.

### Linux

On Debian and Ubuntu, this installs git and gcc:

```
sudo apt install git build-essential
```

`sudo` runs a command with the rights to change the whole system. It asks for your password and shows nothing while
you type it. On other systems the packages have similar names.

The Go in such a package list is often too old. Download it from [go.dev/dl](https://go.dev/dl/): the file for
Linux, `amd64` for most computers and `arm64` for those with an ARM processor. Then, in the folder with the
download, with the name of your file in the second line:

```
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.27.5.linux-amd64.tar.gz
echo 'export PATH=/usr/local/go/bin:$PATH' >> ~/.bashrc
source ~/.bashrc
go version
```

The first line deletes an older Go in that place. The third tells every new terminal where Go is, and the fourth
does the same for this one. The official page writes the line into `~/.profile` instead. A new terminal on the
desktop of Debian or Ubuntu does not read that file until you have logged out and in again.

If `echo $SHELL` ends in `zsh`, write `~/.zshrc` in both lines instead of `~/.bashrc`.

### macOS

Install Go with the package from [go.dev/dl](https://go.dev/dl/). It tells the system by itself where Go is, says
[the official page](https://go.dev/doc/install). Then open a new terminal. This holds for zsh, the shell of macOS, too.

For git, run this and follow the window that opens. [git-scm.com](https://git-scm.com/install/mac) names other ways:

```
xcode-select --install
```

### Windows

1. Install [Git for Windows](https://git-scm.com/install/windows). It brings Git Bash.
2. Install Go from [go.dev/doc/install](https://go.dev/doc/install), tab "Windows".
3. For gcc, install [MSYS2](https://www.msys2.org/). In the window that it opens, run
   `pacman -S mingw-w64-ucrt-x86_64-gcc`.
4. Windows has to find gcc: add the folder `C:\msys64\ucrt64\bin` to `Path`.
   [This page](https://code.visualstudio.com/docs/cpp/config-mingw) shows how. You need only its step "Add the path of
   your ucrt64 bin folder", not its `pacman` command.
5. Close all terminals, open Git Bash, and run the three commands from above.

Or use Linux inside Windows, with [WSL](https://learn.microsoft.com/en-us/windows/wsl/install). Then the
steps for Linux hold.

## 2. Get the course

```
git clone https://github.com/smithlings/golings
cd golings
go run ./cmd/golings watch
```

`git clone` makes a folder `golings` in the folder where you are. `cd` goes into it. All commands of the
course run in this folder.

The first check builds a part of Go for the race detector. It took 45 seconds here, and then half a second.
After 10 seconds you see `Still building and testing. The first run can take a few minutes.` The first
check in chapter 19 took 45 seconds again, and in chapter 27 it took 27, because they build a database and a
network library.

The libraries for chapters 19, 21, 23 and 27 are downloaded when you get there. If you will be without
internet, run `go mod download` before. It fetches all of them, 396 MB.

## 3. Your first exercise

`watch` clears the screen and shows this:

```
golings  [1/384]  exercises/01_basics/01_hello

FAIL  01_basics/01_hello

--- FAIL: ExampleGreeting (0.00s)
got:
Hello
Hello
want:
Hello, Gopher!
Hello, Go!
FAIL
FAIL	github.com/smithlings/golings/exercises/01_basics/01_hello	0.021s
FAIL

Stuck? go run ./cmd/golings hint 01_basics/01_hello (0 of 2 shown)

Watching for changes. Ctrl+C to quit.
```

This is right: every exercise begins broken. The first line names the folder. The middle shows what your
code gave and what the test wants.

1. Leave `watch` running. Open the folder `golings` in your editor, and in it
   `exercises/01_basics/01_hello/hello.go`. The file next to it, `hello_test.go`, is the test. Read it, but do not
   change it. If you have no editor for code yet, [Visual Studio Code](https://code.visualstudio.com) with its
   Go extension is one of [several](https://go.dev/doc/editors).
2. Read the comment at the top of `hello.go`. It explains the idea and says after "Done when" what your code
   has to do.
3. Change the last line of the function and save:

   ```go
   return fmt.Sprintf("Hello, %s!", name)
   ```

4. `watch` sees that and tests again. Now it says something else:

   ```
   exercises/01_basics/01_hello/hello.go:30:9: undefined: fmt
   ```

   Go could not build the program. The numbers are the line and the column. The comment at the top says what
   is missing: `import "fmt"`, below the line that begins with `package`. Add it and save.
5. When the test passes, you see this:

   ```
   PASS  01_basics/01_hello

   Delete the "// I AM NOT DONE" line to move on.
   ```

   Delete that line at the top of `hello.go` and save. `watch` goes on to the next exercise.

Some exercises take long, and that is normal. When you are stuck, open a second terminal in the same folder and run
the `hint` command from the last line. It shows one more hint each time. The answers are in `solutions/`, under
the same path. They are most useful after you have your own.

Some exercises first ask you to write something down. They say `PREDICT` and list the questions. Open the file
`PREDICT.md` in the folder of the exercise, write under each question, and `yes` under the last one. When you have
solved it, our answers stand next to yours, and `watch` waits until you press Enter. To see them again later:
`go run ./cmd/golings run` and the name of the exercise.

### Look at a value

You do not have to guess what a variable holds. Print it, before the `return` of the function:

```go
fmt.Println("name is", name)
```

As long as the test fails, `watch` shows it above the lines with `--- FAIL`. In the first exercise it stands
under `got:`. When the test passes, it is not shown any more.

## 4. Stop, and go on another day

Stop `watch` with Ctrl+C. Your work is in the files, so nothing is lost. To go on, open a terminal, go to the
folder with `cd golings`, and run the same command again. It begins at the first exercise that is not done.
`go run ./cmd/golings list` shows all of them. An exercise that still has its line `I AM NOT DONE` is `todo`, and `list`
does not test it. It tests the others, which can take some minutes when they are many. If you stop it with
Ctrl+C, it leaves out those that it has not tested.

## 5. Choose another exercise

`watch` keeps the order. With `run` you can take any exercise you like, for example when you know the basics
already:

```
go run ./cmd/golings run 05_slices/03
```

`run` tests once. Run it again after each change. `watch` can begin somewhere else too, at a chapter or at an
exercise, and goes on from there:

```
go run ./cmd/golings watch 05_slices
```

You may leave an exercise open for ever. Nothing later asks whether it is done. Only `watch` without a name begins at the first
open one again.

A later exercise uses what the chapters before it have taught. The table in
[Chapters](chapters.md) says what each one is about.

## 6. Get updates

The course changes often. Before you start for the day:

```
git pull --rebase --autostash
```

Your changed files are put aside, the new version comes in, and your files come back. This also works when you
have made commits of your own, and when an exercise that you solved has a new number. Its hints and
predictions are not taken along. An exercise that you solved can be open again, because its test asks for more
now.

### When git says CONFLICT

An exercise that you solved was changed in the same lines. Git says `Merge conflict in` or `resulted in
conflicts`, and `git status` lists the files as `both modified`. This keeps your version, here for the first
exercise:

```
git checkout --theirs -- exercises/01_basics/01_hello/hello.go
git add exercises
```

(In this moment, git calls your version "theirs".) Do the first line for each file. What comes last depends on
what git said:

- `Your changes are safe in the stash`: run `git restore --staged .` and then `git stash drop`. The second
  command deletes the copy that git had put aside, so look first whether your files are there.
- `could not apply`, and the name of your commit: run `GIT_EDITOR=true git rebase --continue`. The first
  word keeps git from opening an editor for the message of the commit. `git rebase --abort` goes back to where you were
  before the pull.

Then test the exercise again with `run`. It can fail now, because the new version may ask for more than your old file
has. This shows the new version of the file, and you take over what is missing:

```
git show origin/HEAD:exercises/01_basics/01_hello/hello.go
```

Or begin with the new version, see 8.

## 7. Keep your answers in git

You do not have to. If you want to have a history of your answers, tell git once who you are, in this folder:

```
git config user.name "Ida"
git config user.email "ida@example.com"
```

Then, whenever you like:

```
git add exercises
git commit -m "chapter 1 done"
```

The commits stay on your computer. You cannot push them to our repository. To keep them online too, make a
[fork](https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/working-with-forks/fork-a-repo) on
GitHub.

If you use [lefthook](https://github.com/evilmartians/lefthook) (`lefthook install`), it prints a line after a
checkout or merge when your branch is behind its upstream, and it refuses a push from a branch that is behind.
It only fetches: it never pulls or changes your files, and offline it does nothing. To push anyway, use
`git push --no-verify` or `LEFTHOOK_EXCLUDE=behind git push`. Its checks for commits are off, so you can write any
message you like.

## 8. Start again

**One exercise.** Two commands, and nothing brings back what they delete. Copy your files to another place first if
you want to keep them.

```
git checkout origin/HEAD -- exercises/01_basics/01_hello
```

This **deletes your answer** and brings back the files as they were at your last `git pull`. (If you had committed
your answer, it is still in your history.) Files that you added to the exercise yourself stay.

```
rm -r .golings/*/01_basics/01_hello*
```

This **deletes what the runner remembers about this exercise**: which hints you have seen, the first answers that
you wrote down, and copies of your code after each stage. If there is nothing yet, you read `No such file or
directory`, or `no matches found` in zsh, and that is fine. Type the name of the exercise with care: `rm` does not ask.

**All of them.** Give the folder another name and get the course again. Your old answers stay in the old folder.

```
cd ..
mv golings golings-old
git clone https://github.com/smithlings/golings
```

## 9. When something goes wrong

| You see | What it means |
| --- | --- |
| `go: command not found` | Go is not installed, or the terminal does not find it. On Linux, look with `ls /usr/local/go/bin`. If `go` is there, run the third and the fourth line from the Linux part of 1. On macOS and Windows, open a new terminal |
| `The tests need a C compiler`, or `-race requires cgo` | Install gcc, see 1. Setting `CGO_ENABLED`, as Go advises, does not help |
| `no exercise is called`, or `fits 5 exercises` | The name after `run` or `hint` is wrong or too short. `go run ./cmd/golings list` shows all names |
| `go.mod file not found in current directory` or `directory not found` | You are in another folder. Go to the folder `golings` with `cd` |
| `dial tcp: lookup proxy.golang.org`, `no such host` | A library has to be downloaded, and there is no internet |
| `The tests did not finish within 1m0s` | Your code has a loop that never ends, or it waits for ever, or the computer is slow. For a slow one: `GOLINGS_TIMEOUT=5m go run ./cmd/golings watch` |
| `stopped.` and a number of exercises that `were not tested` | You pressed Ctrl+C while `list` was running. Your work is still there |
| `is not done` and `exit status 1` | Nothing is broken. The exercise is not solved yet |
| red lines in the editor under `exercises/` | The exercises are broken until you solve them. Trust `watch` and not the number of red lines |

If an exercise seems wrong, it may be. Tell us in an
[issue](https://github.com/smithlings/golings/issues), with the name of the exercise and what you saw.

## 10. A program of your own

Nearly all exercises are packages that a test calls, not programs that you can
start. For one of your own, make a folder outside golings, with a file
`main.go`:

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello from my own program")
}
```

In that folder, `go run main.go` starts it. A program begins in the function
`main` of the package `main`. Every file in the folder starts with
`package main`. Once there is more than one, run `go mod init hello` there
once, and then `go run .` starts all of it.

## 11. Take it off your computer

If you set up an extra pack, undo that first: `go run ./cmd/golings setup postgres --remove`. Then delete the
folder `golings`, and your answers with it.

What Go has built and downloaded lies elsewhere. `go clean -cache` deletes the first, `go clean -modcache` the
second. Both hold for all Go programs on the computer, and Go fetches again what it needs.
[This page](https://go.dev/doc/manage-install) says how to remove Go.
