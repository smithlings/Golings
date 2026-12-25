# Key

## alerts.go:25
kind: problem
also: 24, 13-14, 51-52
cue: zero-or-absent
Mail means "no limit" with its 0, and All reads "no characters". Every alert is longer
than 0, so it is cut to nothing, and from tonight on all mails are empty. The mails worked
before, and nobody asked for a change there.

An "if limit > 0" in All repairs the mails. But the cause is the interface. Only the phone
has a limit, and now every sender has to answer a question that makes sense for one of
them. Mail had no good answer, so it made one up. Let Phone cut its own text in Send, and
the interface keeps its one method. When all senders do have a limit, a method for it is
right.

## alerts.go:35
kind: problem
also: 36, 39
cue: copied-value
Send has a value receiver, so it gets a copy of the Phone, counts in that copy, and throws
it away. sent is 0 at every call, and the limit is never reached. The next broken sensor
sends its 700 messages again.

The compiler does not mind, because writing into a copy is allowed. With func (p *Phone)
the count stays. Then only a *Phone is a Sender, and the compiler finds the places that
still pass a Phone. For Mail and for MaxLength, which only read, a value receiver does no
harm.

## alerts.go:55
kind: problem
also: 56, 37
cue: error-identity
The text of an error is written for people, and others write such texts too. When the
phone company answers "credit limit exceeded", the word is in it as well. Then no message
goes out, All returns nil, and nobody hears about it until somebody pays the bill. In the
other direction it breaks when a colleague makes the text of Send nicer.

Chapter 10 shows the way out: give the error a name, var ErrLimit = errors.New("limit
reached"), wrap it in Send with %w and ask with errors.Is(err, ErrLimit). Looking for a
word is a last resort for a library that offers nothing else.

## alerts.go:43
kind: fine
cue: copied-value
The 160 is a number in the middle of the code, and the receiver is a value although Send
needs a pointer. Neither does harm. The number stands once, under a name that says what it
is, and this method only reads. Many teams give all methods of a type the same kind of
receiver, and that is a good habit. It is not what lets the 700 messages through.

## alerts_test.go:20
kind: extra
cue: weak-test
The fake answers with 500, which neither of the real senders does. So no test ever meets
the 0 of Mail. One test that sends an alert through a real Mail, with a Post that writes
down the text, shows the empty mail at once.

## alerts_test.go:35
kind: extra
cue: weak-test
The limit is 5, and the test sends one message. A test of a limit has to go one step past
it: limit 2, three alerts, and count what the gateway got.
