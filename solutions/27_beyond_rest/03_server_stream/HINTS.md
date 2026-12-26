Hints for this exercise, from far to near. Take one at a time.

## Count the ways in which a stream can end

The trip is over, the client leaves, or something breaks. For Watch and for Ride, ask of
each one: which line notices it?

## Watch waits in one place only

`for name := range arrivals` wakes up when a tram moves or the channel is closed, and for
nothing else. Wait for two things at once: a select over `stream.Context().Done()` and
`name, ok := <-arrivals`, as in 13_channels. ok is false when the channel is closed.
Send returns an error too.

## Not every error of Recv is a failure

io.EOF says that the server is done. In Ride, that is the end of the trip, and the stops
until then are the answer. Ask for it before the other errors.

## Ride gets off and does not say so

When Ride returns at its stop, the server does not learn of it, because the ctx of the
caller goes on. Make a ctx of your own with context.WithCancel, call Watch with it,
and defer the cancel function.
