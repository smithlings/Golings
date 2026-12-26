# Key

## 1
verdict: fine
cue: discarded-error
The error of Close goes nowhere, and here nothing is lost with it. The file was only read.
When ReadAll says that it has everything, a Close that fails cannot take it away again.

What is on its way to the disk is another matter: if this function wrote the file, Close
could be the first to hear that the disk is full. Also look at the last line. It returns
the text together with the error, and that is all right as long as the caller looks at the
error first, which every caller in Go should do.

## 2
verdict: broken
cue: error-identity
Each call of ErrTooHeavy makes a new error. The one in the letter and the one in the
question have the same text, but errors.Is does not compare the text. It asks whether they
are the same value, and errors.New returns a new one each time. So the answer is always
false, and nobody is offered a parcel.

The %w is right and does not help. What is missing is one value that both sides use: var
ErrTooHeavy = errors.New("too heavy for a letter"). As a function it would be fine if
callers only printed it.

## 3
verdict: fine
cue: typed-nil
Join puts all the errors into one, and the message has a line for each. For a good parcel
errs is empty, and there is no if for that at the end. None is needed, because Join
returns nil when it gets no errors, or only nil ones.

It is a good habit to be suspicious here, since an error that holds an empty thing is not
nil. A type of your own, such as type Problems []error, returned as an error without a
check, would be a problem for every good parcel.

## 4
verdict: broken
cue: discarded-error
With a loose cable everybody pays for 1000 g, whatever they bring. The clerk could notice
only from the price, and a wrong price for a parcel looks like any other.

The line in the log shows that somebody thought about it. But the log is read by a
technician, perhaps tomorrow, and the customer pays now. The caller gets no sign that the
weight was made up. With (int, error) as the result, the counter could ask the clerk to
type the weight. If the clerk saw the 1000 on a screen, marked as a guess, and could
change it, going on would be fine.

## 5
verdict: fine
cue: untrusted-input
A program that stops because of a text looks bad. But who writes this text? A programmer,
in the line above. If it is wrong, it is wrong on every computer and at each start, so the
first one who starts the program sees it, and no customer ever does. To return an error
here would only move the question: what should the rest of the program do without the size
of a letter?

The name says it too. Must is the usual word in Go for a function like this one.

## 6
verdict: broken
cue: error-identity
Accept returns a pointer, and Over looks for the struct. *TooLong and TooLong are two
types, and As wants exactly the one that long has. So it finds nothing, and the screen
shows 0 cm for each parcel that is too long.

The & in both places makes it look right. But &long only tells As where to put what it
finds. The compiler cannot help, because both types are errors: a method with a value
receiver belongs to the pointer as well. Either return TooLong{...}, or write var long
*TooLong. With a pointer receiver, go vet would report the call of errors.As, because then
TooLong is no error at all.

## 7
verdict: broken
cue: discarded-error
Somebody knew that Close can fail, and that a deferred function can still change a named
result. It changes it every time. When a line cannot be written, return err puts that
error into the result, and then the deferred function writes the answer of Close over it.
If Close works, that is nil. Half a report looks like a whole one.

Keep both: err = errors.Join(err, w.Close()). It is nil only when both are. With no loop
above it, and nothing else that can fail, the short form would be right.

## 8
verdict: depends
cue: zero-or-absent
Does the other program write a file on a day without closed streets? If it writes none,
then no file means no closed streets, and this is right. If it always writes one, an empty
one on a good day, then a missing file means that the other program did not run. The vans
drive into the closed streets, and nobody has seen an error.

The code separates the one error from all others, which is good work. It cannot know what
that one means. Look into the folder of last month, and count the files.

## 9
verdict: broken
cue: untrusted-input
People make typing errors, so both of these will happen on the first day. A customer who
types four digits should read "a post code has five digits". Here the function stops the
work instead, and in many programs the whole program with everybody else in it.

The caller cannot see this coming either, because nothing in func Nearest(...) string says
that it can fail. A second result would: (string, error). If the codes came from our own
list and had been checked before, a panic for a wrong one could be right, since that would
be our bug.

## 10
verdict: fine
cue: error-identity
For a missing plan the driver reads "open plans/van7.txt: no such file or directory". It
says what was tried, with which file, and why it did not work. "open plan: open
plans/van7.txt: ..." would say it twice.

Words of our own are worth it when they add something that the error does not have, such
as the number of the tour. Many functions return an error that does not name the file or
the customer, for example strconv.Atoi, which does not know what the number is for. The
ones of package os that work with a path do name it.
