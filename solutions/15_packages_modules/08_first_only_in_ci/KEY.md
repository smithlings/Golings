# Key

## a
cost: half a day
The server had Go 1.27.0, and Paul has 1.27.1. Now both have 1.27.1. The message is the same,
in the same line.

## b
cost: 1 minute
Paul's folder is clean, git status has nothing to list. His last commit is 7c1e0f4, with two
files: one changed, one new. The server has built 7c1e0f4.

## c
cost: 10 minutes
The server is green, and the page is online at noon. In the new file there is now nothing
but the package line. Next week Paul adds the seats at the front there, and the server says:
undefined: atFront.

## d
cost: 20 minutes
The first build after that takes four minutes and not ten seconds, because everything is
compiled again. Then it stops with the same message.

## e
cost: 1 minute
On the server:

    [page.go trip.go] [seats_windows.go]

You ask Paul to type the same line. On his laptop:

    [page.go seats_windows.go trip.go] []

## cause 1
verdict: wrong
The first thing to think of, because it happens to everybody. The author has the file, git
does not, and the server cannot know. It is also the cheapest idea to test. Which check
shows whether a file is missing in the commit?

## cause 2
verdict: wrong
An older Go can lack a function of the standard library, or a new form of the language. Then
the message names that function, or the version that is needed. withView is Paul's own
function, and no version of Go brings it along. Which check shows where the server looks
for it?

## cause 3
verdict: right
The file is called seats_windows.go, because it is about the seats at the windows. The go
command reads the end of a name differently: _windows.go is only compiled for Windows. Paul's
laptop runs Windows, the server runs Linux. There the file is ignored without a word, and
page.go calls a function that nobody has written.

Rename the file, to window_seats.go for example. Nothing in it has to change. In real
projects the same happens with _linux, _arm64 and _js, and with a name that ends in _test.go,
which is only compiled for tests. Before you push, GOOS=linux go build ./... shows on
any computer what the server will say.

## cause 4
verdict: wrong
The go command keeps finished packages, but it finds them by the content of all their
files. As soon as one letter changes, it compiles again. So an old one is almost never the
reason, although emptying the folder is a popular first move. Which check shows what the
server compiles, and not only what it says?

## order
moves: e
cue: breaking-change
The message says that the compiler has not seen the function, so ask which files it was given.
One minute, and the answer settles all four causes: the file has arrived, the server reads
it, and leaves it out. Asking Paul for his git status first is a good start too. It takes the
same minute and says that both computers have the same files, but not yet what each makes of them.

The other three try to repair before anybody knows what is broken. The new version of Go costs
half a day and changes nothing. Moving the function is the most dangerous one, because it
works. The page is online, and the file still waits there for the next function. When
something helps and you cannot say why, you are not done yet.
