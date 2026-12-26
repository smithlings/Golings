# Key

## settings.go:30
kind: problem
cue: error-identity
The text of the error now names the file, as support asked, but %v copies only
the text. errors.Is(err, ErrMissing) is false from here on, so the setup page
shows an error where it used to open. The comment on ErrMissing, a few lines up,
is the promise that breaks.

The next branch uses %w and is right, which makes the first one easy to skim
past. The new test checks the text and not the identity, so it stays green. %v
is the right choice when you do not want callers to depend on the inner error.

## settings.go:41
kind: problem
also: 50
cue: discarded-error
Save has written the file, and Close is the last chance to hear that it did not
arrive: some file systems report a full disk or a lost network share only there.
The error is dropped, Save returns nil and the owner sees "saved".

The same line in Load is fine. That file was only read, so a failing Close loses
nothing. The difference is not the line but the direction of the data.

## settings_test.go:22-25
kind: extra
cue: weak-test
The new test asks only whether the message names the file. The promise that the
setup page depends on is errors.Is(err, ErrMissing), and no test checks it, which
is why the change on line 30 of settings.go went through with green tests. One
more condition here would have caught it.

## settings.go:44-46
kind: problem
cue: zero-or-absent
The comment on FreeShippingFrom says that 0 means shipping is always free. Save
leaves a 0 out, and Load fills a missing key with 5000. An owner who chooses free
shipping gets a limit of 50.00 after the next restart, and no error anywhere.

You can only see this by holding Save, Load and the comment next to each other,
which is most of what reviewing is. If 0 meant "use the default" the condition
would be right.

## settings.go:43
kind: fine
cue: discarded-error
Fprintf returns an error that nobody looks at. It writes to a strings.Builder,
whose Write never fails, so there is nothing to handle. Written straight to w,
the same line would be a real problem.

## settings.go:42
kind: style
The name ln suggests one line and holds the whole file. A better name would be
nice, and it is not worth a comment in a review with three real problems in it:
each remark that does not matter makes the others easier to ignore.
