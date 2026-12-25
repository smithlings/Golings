13_channels/06_goroutine_leak

Cancelling the context is not enough. It ends the request, but afterwards the
goroutine still wants to send its result. So for every goroutine you start,
ask how it ends when nobody waits for it. An errgroup does not answer that for
you when nobody calls Wait.
