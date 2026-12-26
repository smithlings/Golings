# Key

## hall.go:98-101
kind: problem
also: 89, 90, 91, 92, 93, 94, 96, 106, 107, 108, 113
cue: check-then-act
booked takes the lock, looks and gives the lock back. move takes it again some lines
later and writes without looking a second time. If Tom books the 9th in between, he sees
his booking on the page, and then Ana's move writes over it. Nobody gets an error, and
on the 9th two parties stand at the door.

There is a lock around each step, which is why the change looks safe and -race stays
silent. The lock has to cover the check and the write together, as it does in book. With
the check moved below a.mu.Lock() this is right. If only the caretaker could change
bookings, from one window, nobody could come in between.

## hall.go:120-122
kind: problem
cue: bytes-not-characters
The description allows 200 characters, and len and text[:200] count bytes. An é has two
bytes. A message of 199 plain letters and an é at the end has exactly 200 characters,
and it still loses half of the é. The caretaker sees a � there. A message in Greek is
cut after about 100 letters.

Converting to []rune before the length is checked and the text is cut keeps the promise.
The test does not notice, because its message is short. If the limit were there to keep
a database column of 200 bytes from overflowing, bytes would be the right unit, but the
cut would still have to stop between two characters.

## hall.go:134
kind: problem
also: 118
cue: repeated-effect
The answer to the POST is the page itself. The browser now remembers a form as the way
to this page. When somebody reloads it to see whether the caretaker has replied, it asks
"send the form again?", most people say yes, and there are two messages. The caretaker
does what each one says and puts out 80 chairs.

book and move do it right: they answer with 303, and the browser gets the page with a
GET, which can be repeated as often as you like. The user still sees the page with the
new message, as the description wants. For a form that only searches, answering directly
would be fine. In real programs this one shows up as "customers write everything twice".

## hall_test.go:47-50
kind: extra
cue: weak-test
A fair remark. The answer to this POST is the page, and the test takes that for right.
In a browser a reload then sends the POST twice. The other two forms are expected to
give 303, and the status is not checked here. A message with 200 characters and an
accent at the end is missing as well.

## hall.go:49-52
kind: fine
also: 45
cue: untrusted-input
template.HTML around something that a user typed is a good reason to stop. Here the text
goes through template.HTMLEscapeString first, so every < has become &lt; before the only
tag is added, the <br> written in this file. The other way round it would be wrong:
replacing first and escaping then would show the <br> as text, and without the escaping
a message could bring a script.

## hall.go:56
kind: fine
cue: handed-out-state
maps.Clone is shallow: the copy has its own days, and each Messages slice in it still
points to the array that the App uses. The page is built after the lock is gone, while
somebody may add a message. That is safe here. A Booking in the copy has its own length,
append writes only behind it, and a reader never looks past its own length. It would be
a data race if the program ever changed or removed a message that is already there.

## hall.go:110
kind: fine
also: 131
cue: untrusted-input
from can be any text that a visitor sends, and it goes into the answer. http.Error sends
its answer as text/plain and tells the browser not to guess another type, so a script in
from is shown as text and does not run. In a page of type text/html it would have to be
escaped.

## hall.go:126-127
kind: fine
cue: copied-value
b is a copy of the struct in the map, and append to a copy would be lost. The next line
stores the copy under the same day, and both lines are under the lock. In a map of
structs that is the way to change one. The bug would be to leave out the second line.
