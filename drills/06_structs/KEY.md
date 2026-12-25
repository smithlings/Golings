# Key

## 1
verdict: fine
cue: captured-variable
Since Go 1.22 each round of a for loop has its own copy of the variables that the loop
declares. That is true for the three-part form as well as for range. The first function
says 6, the last one 9.

If you have learned Go from an older book, you expect 10 four times. That was right
until 2024, and it is still what happens in a module whose go.mod names a version before
1.22. You will also see the line `hour := hour` in older code. It did the same by hand,
and it can go now.

## 2
verdict: broken
cue: handed-out-state
Players returns the slice of the team itself. The website sorts it, and so it sorts the
team. From then on the first board belongs to whoever comes first in the alphabet.

The field is not exported, which looks as if nobody outside could change it. That
protects the field and not the names in the list. Return slices.Clone(t.players), and
the caller can do what it likes. In real code this shows up far away from its cause: the
website works, and the arbiter's list is wrong, but only after somebody has opened the
page.

## 3
verdict: depends
cue: handed-out-state
The open fact: does any caller write to the slice, for example by sorting it? As long as
all of them only read, sharing it is right and saves a lot of memory. One caller that
sorts it by name is enough, and "the newest first" is no longer true for all the others.

If you keep it like this, say so in the comment: "The caller must not change the slice."
Several functions in the standard library do the same. You could also return one game at
a time, or an iterator, and then there is nothing to change. In real code, look at the
callers first. A search for the name of the method takes a minute.

## 4
verdict: fine
cue: handed-out-state
The field is an array, not a slice. The length stands in the type: [2]int. An array is a
value like a number, and returning it copies both elements. The screen can swap its copy
as often as it likes.

Read the type of the field before you worry about the return. Arrays are rare in Go
code, and they are useful for exactly this, a small fixed number of values. In real code
you meet them as checksums, such as the [32]byte that sha256.Sum256 returns.

## 5
verdict: depends
cue: captured-variable
The open fact: does do call the function before it returns, or does it keep it for
later? If it calls it at once, minutes still has the value of this round, and the studio
hears 3, 2, 1. If it puts the function into a list and works through that list later,
the loop has already counted down, and the studio hears 0 three times.

The variable is a parameter, so there is one for all rounds, whatever the Go version.
You can make the question go away: with `m := minutes` above the call and m in the
function, both kinds of do are fine. In real code you would write it that way and not
look it up.

## 6
verdict: broken
cue: shared-backing-array
NewRound keeps the slice that it is given, and Evening gives it the same one three
times. Each draw writes over the one before. At the end all three rounds show the pairs
of the last one.

Assigning a slice to a field copies where it begins and how long it is, and not the
names in it. A constructor that keeps a slice should make its own copy: `Round{tables:
slices.Clone(tables)}`. Then it does not matter what the caller does with the slice
later. Making a new slice inside the loop repairs this evening as well, but the next
caller can fall into the same hole. In real code the two functions stand in different
files, and each looks right by itself.
