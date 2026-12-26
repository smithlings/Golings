# Key

## 1
verdict: broken
cue: zero-or-absent
A game with the rating 0 and a game without a rating both give 0. The page says "not rated
yet" about the worst game of the club, and somebody takes it home.

The type parameter has nothing to do with it: a lookup in a map gives the zero value for a
missing key, whatever the types are. The map does know the difference, and the function
drops it. rating, ok := ratings[game] and two results keep it. If ratings went from 1 to
10, 0 would be free to mean "none", and the code would be fine.

## 2
verdict: fine
cue: shared-backing-array
Every table is a window onto players, and appending to a window is the classic way to
overwrite what comes after it. Here the first player of the next table would be replaced
by a referee. It does not happen, because slices.Chunk returns windows without any spare
room. "No capacity beyond the length" means that append finds no place behind the fourth
player, and has to make a new array for each table.

With a loop of your own and players[i:i+4] the bug is there. players[i:i+4:i+4] avoids it,
and Chunk does the same.

## 3
verdict: broken
cue: number-edges
For hours it is right. For minutes T is int, so sum / T(len(times)) is a division of whole
numbers, and the rest is gone before float64 sees the result. 45 and 50 minutes give 47.0
and not 47.5.

One line of generic code is two divisions, and which one runs is decided by the caller. A
test with hours says nothing about minutes. Convert both sides first: float64(sum) /
float64(len(times)). Whenever a constraint allows integers and floats, try / with both.

## 4
verdict: depends
cue: shared-backing-array
Does anybody still need the order in which the games were bought? The function sorts the
slice of the caller and returns that same slice. If the caller has just read the games for
this page, that is fine and saves a copy. If another page shows "bought last" from the
same slice, that page is wrong from now on.

The result looks like a new list, which is why nobody expects the old one to change.
slices.Sort changes its argument too, but it returns nothing, so everybody can see what it
is for. slices.SortedStableFunc returns a new slice, and there is nothing left to ask.

## 5
verdict: broken
cue: handed-out-state
box := standard copies the struct, and the only thing in it is a map. A map value points
to its data, so box and standard share it. The game for Monday goes into the standard set,
and on Friday the box holds the picks of all hosts so far.

It looks like a copy, and for a struct of numbers and strings it would be one. Ask what is
in the struct before you trust an assignment. maps.Clone(standard.items) gives the box a
map of its own. If the set were made new for each call, sharing would do no harm.

## 6
verdict: fine
cue: untrusted-input
A panic because of bad data is wrong nearly everywhere, and here it is the right answer.
The data is part of the program. If it is broken, a programmer made a mistake, no user can
do anything about it, and the program stops at once with the reason, on the first test
run.

The error is not lost: it is the text of the panic. The name must is the usual warning, as
in regexp.MustCompile. With a file that a member can edit, the same line would end the
whole program because of a comma, and then the error has to go back to the caller.

## 7
verdict: broken
cue: shared-backing-array
Take Chess, Go, Ludo, and Chess and Go are lent. The loop looks at place 0, and Remove
moves the others one place to the left, in the same array: Go, Ludo, and an empty name.
The loop goes on with place 1, which is Ludo now. Go has moved to a place that the loop
has already passed, so it stays on the shelf although it is lent.

Two lent games side by side are enough, and a test with one lent game passes. The iterator
hides that the loop walks over the very array that Remove changes. One call of
slices.DeleteFunc with lent does the whole job. With a Remove that builds a new slice, the
loop would be right.

## 8
verdict: fine
cue: map-order
Deleting from a map while a loop runs over it is allowed in Go, and the language says what
happens: an entry that is deleted before the loop reaches it is not visited, and every
other one is visited once. maps.Keys does not make a list first, it runs over the map
itself, so the same rule holds.

It looks wrong for two good reasons. In many languages this is an error, and in Go it is
one with a slice, where the others move. In a map nothing moves. The order is different on
each run, and here the result does not depend on it. Adding entries during the loop is
another matter: whether the loop sees them is left open.

## 9
verdict: fine
cue: zero-or-absent
var best T is 0 for numbers, and a search that starts with 0 is wrong as soon as all
results are below it. This one does not start with 0. i == 0 takes the first result
whatever it is, so -5 and -3 give -3.

The zero value does leave the function when the list is empty, and the second result says
that it means nothing. Without i == 0 an evening of only bad games would have a best
result of 0, which nobody had. slices.Max does the same work, but it panics for an empty
list, so the check would only move.

## 10
verdict: broken
cue: captured-variable
Capitals reads nothing at noon. It returns a function, and that function looks at the
games when somebody ranges over it, at six. When a name was corrected at three, the poster
shows the new one, and when the games were sorted, it shows them in the new order. If
nobody wrote into the slice in the afternoon, the poster would be right.

A result of type []string would hold the names from the moment of the call. An iterator is
a promise to look later. That is what you want for a long file, of which only a part is
needed. For a list as it was at noon, take slices.Collect(Capitals(games)) at noon.
