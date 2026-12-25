Hints for this exercise, from far to near. Take one at a time.

## Two translations, one on each side

Reserve runs on the server and turns Go errors into codes. Book runs at the client and
turns codes back into Go errors. Begin with Reserve, because Book can only see what
Reserve sends.

## On the server, one case for each kind of error

Check the two empty texts before Save. After Save, ask with errors.Is, because the errors
are wrapped, and answer each kind with status.Error and its code. The context has two
errors to ask for, context.DeadlineExceeded and context.Canceled. Whatever is left goes to
o.Log, and the client gets codes.Internal with a sentence of your own.

## At the client, ask for the code

`status.Code(err)` works for every error, and gives codes.OK for nil. For NotFound,
wrap ErrNoSeat with %w, for AlreadyExists ErrTaken, and for the rest err itself.

## The two seconds

context.WithTimeout from 13_channels gives the call a limit. If the ctx that Book was
given ends sooner, the new one ends with it, so there is nothing to compare. The limit
belongs in Book: it travels to the server with the call.
