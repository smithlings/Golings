# Your first own program

In the exercises so far, somebody else chose the file, the function and its name. Here you make a
whole program, in a folder of your own. You start it yourself, and you can keep it. The test looks only
at what the program prints. It never reads your code, so write it the way you like.

## The program

You write down how long you have worked, in a text file such as `week.txt`, with one line for each time:

```
7:45 Monday
8:10 Tuesday
6:30 Wednesday, left early
```

Your program adds it up. By hand that is slow, because an hour has 60 minutes and not 100:

```
$ hours week.txt
22:25
```

- A line begins with a time: the hours, a colon, and two digits for the minutes, without a plus or a
  minus. After that comes a space and what you like, or nothing.
- Lines with nothing in them do not count.
- The last line that the program prints ends with the total. What it prints before is up to you.

## Step by step

Do one step, look at what happens, and go on.

**1. An empty folder.** Make it next to the folder of golings, not in it. In a second terminal:

```
cd ..
mkdir hours
cd hours
go mod init hours
```

The last command makes the file `go.mod`. With it, Go knows that this folder is a program of its own.

**2. The smallest program.** In the folder `hours`, make a file `main.go` with this in it:

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println(os.Args)
}
```

Start it with `go run . week.txt`. The dot means "the program in this folder". It prints two words, and
the first one is long and looks different each time:

```
[/tmp/go-build2816370/b001/exe/hours week.txt]
```

`os.Args` is a slice with the words that started the program. The first one is the program itself, and
`os.Args[1]` is the first word after it.

**3. Tell golings where it is.** `pwd` prints the full path of the folder that you are in. (In Git Bash on
Windows it is `pwd -W`.) Open the file `WHERE` next to this text, and write that path in place of the two lines
there. From now on, `watch` tests your program each time you save `main.go`, and
shows what it has printed. It fails, of course.

**4. Read the file.** Write a `week.txt` with the three lines from above, and save it in `hours`. Then let
your program read the file that it is told, and print what is in it. You know `os.ReadFile` from 10_errors/01.

**5. One line after the other.** This gives you the lines of a text, each with its line end:

```go
for line := range strings.Lines(text) {
```

`text` has to be a string. Take the time from the front of each line and print it. You have cut texts apart and
made numbers of them before.

**6. Add it up**, and print the total.

**7. When something is wrong.** A program has two outputs. The normal one is for results. The second one,
`os.Stderr`, is for complaints. And when it ends, it gives back a number, the exit code: 0 for "all is well",
another one for "that did not work". Other programs look at it.

```go
fmt.Fprintln(os.Stderr, "the shop is closed")
os.Exit(1) // the program ends here
```

In the terminal both outputs look the same. `go run` shows an exit code other than 0 as `exit status 1`.

## Done when

Done when: the program does what stands above, and

- it comes to an end. The test stops it after 10 seconds,
- it takes the file that it is told, whatever its name is and in whichever folder,
- the total goes on after 24 hours, and has two digits for the minutes: `40:05`. For a file without
  any time it is `0:00`,
- in these cases it prints nothing to the normal output, a reason to `os.Stderr`, and ends with a code
  other than 0:
  - it was started without a file name, or with more than one,
  - the file cannot be read. The reason has the name of the file,
  - a line does not begin with a time, such as `Monday 7:45`, `7.45 Monday`, `7:5 Monday`, `7:60 Monday`
    `-1:30 Monday` or `7:+5 Monday`. The reason has that line in it, so that you find it in the file.

## When it works

Run `go build` in the folder `hours`. It makes a file `hours`, or `hours.exe` on Windows. That is your
program, and `./hours week.txt` starts it without Go. Use it, change it, give it to somebody. What would make
it better for you: the hours of each day, or what they are worth in money?

The course ends with another exercise of this kind. That one is bigger, and nobody tells you the steps.
