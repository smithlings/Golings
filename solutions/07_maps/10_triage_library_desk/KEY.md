# Key

## 1
verdict: broken
cue: map-order
When two titles have the same count, the order of the range decides, and that
order is random. The two posters can name different books on the same afternoon.

What gave it away is a single winner picked while ranging over a map. The count
alone does not decide it, so something else has to: here, chance. Breaking the
tie by title makes the answer the same every time. If two titles could never
have the same count, the code would be fine. In real code this shows up as a
test that fails once a week, or as a cache that is rebuilt although nothing has
changed.

## 2
verdict: fine
cue: zero-or-absent
The first loan of a reader finds no entry. The missing key reads as a nil slice,
append accepts nil and returns a new slice, and the assignment stores it. No
check for the key is needed.

It looks as if a step is missing, and people who come from other languages often
add an if that creates the empty slice first. That is harmless and does nothing.
The order is right too: the loop runs over a slice, so each reader's titles stay
in the order of the loans.

## 3
verdict: broken
cue: copied-value
loans[barcode] returns a copy of the struct. The copy gets one more renewal and
is thrown away when the function returns, so the map says 0 for ever and the
fourth renewal is accepted like the first.

The compiler refuses loans[barcode].Renewals++, and people reach for a local
variable to get past that message. Then the line that stores it back,
loans[barcode] = loan, is easy to forget. It would be fine if the map held
pointers. A test that only checks for a nil error passes here. Look for one that
renews four times, or that reads the map again.

## 4
verdict: broken
cue: shared-backing-array
maps.Clone copies the keys and the values, and each value here is a slice: a
small header that points at an array. Both plans point at the same Monday, so
Ines appears in this year's plan as well and opens the doors a few weeks early.

The clone makes the code look careful, which is why this passes a review. It
would be enough if the values were strings or numbers, or if the function
replaced the whole list: next["Monday"] = []string{"Ines", "Tom"} touches only
the new map. In real code the clone and the edit are usually far apart, in two
different files.

## 5
verdict: fine
cue: nil-map-write
Reading a nil map is allowed and finds nothing, so ok is false and the branch
gets the usual 25. Picture books at 0 cents work as well, because the code asks
ok and does not compare the fee with 0.

The nil in the text is there to make you nervous, and the question to ask is
whether the map is read or written.  Settings like these are often nil in real programs,
because nobody filled in that part of the file, and a guard for nil in front of
every read only adds noise.

## 6
verdict: fine
cue: map-order
The range visits the names in a random order, and here that changes nothing. Each
name goes to a key of its own, so every entry survives and the finished map is
the same after every run.

Whenever a map is turned around, ask whether the values are unique. The text says
that they are. If Tom and Ines shared the phone in the reading room, both would
write to the same key, one name would be lost, and which one would change from
run to run. Nothing reports that, except that the result is shorter than the
input. In real data the values are often unique on the day the code is written,
and then someone new joins.

## 7
verdict: broken
cue: nil-map-write
OpenBranch sets the name and leaves waiting nil. Position works, because reading
a nil map finds nothing and answers 1. The first reader who joins a list makes
the program panic with "assignment to entry in nil map".

The append on the right is fine. The store on the left is the problem, as it would be in
a map of maps where the inner map is missing. When a struct has a map field, look for
the line that makes the map. It can be in the constructor, or in Join behind a check for
nil. In a real program Position may be called for weeks before the first Join, so the
branch looks healthy when it opens.

## 8
verdict: fine
cue: map-order
The range still visits the titles in a random order, but the largest of a few
numbers is the same whatever order they arrive in. A tie does not matter either,
since both titles give the same number.

Look at what comes out of the loop: a number that all the winners share, and not the
name of one winner. A sum or a count of integers is safe for the same reason. The
answer flips as soon as the function also returns the title. Starting at 0 is safe
because every count is at least 1. For temperatures it would be a bug.

## 9
verdict: broken
cue: zero-or-absent
A missing reader and a reader with a limit of 0 both give 0, and the code treats
both as "nothing entered". The one person who should not borrow anything gets
ten books.

Only the second result of a lookup can tell the two apart, and the code does not ask
for it. Here limit, ok := limits[reader] would do. If the desk never entered 0, or
if 0 meant "the usual", this code would be right, so the sentence about the lost
book decides it. In real code the 0 often arrives later, as a new rule on top of a
lookup that nobody reads again.

## 10
verdict: broken
cue: copied-value
Renew has a pointer receiver, so it does change the Loan it is called on. That Loan
is the variable loan, a copy of the entry in the map. The copy counts to 1 and
is gone when RenewAtDesk returns, so the desk never refuses anybody.

The star makes the code look repaired. Follow the pointer back to what it points
at. Calling loans[barcode].Renew() directly does not compile, because an entry of
a map has no address, and the local variable that satisfies the compiler is the
bug. With a map[string]*Loan the code would be right. Storing loan back after the
call works too. In real code the method has good tests of its own, and nobody
tests the line that calls it.
