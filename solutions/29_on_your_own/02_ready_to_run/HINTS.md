Ask for one hint at a time. The first two are for stage 1, the last two for stage 2.

## Stage 1: before the server exists
Read both settings first and collect what is wrong with them. Report all of it together, and end
with code 1. os.Stat tells you whether something exists, and whether it is a folder. log.Fatal
writes to stderr and ends with code 1, and so does your own os.Exit(1) after a Fprintln to os.Stderr.

## Stage 1: the port and the version
srv.ListenAndServe does two things at once, and the port is known only in between. Do them one by
one: net.Listen("tcp", addr) returns a listener that knows its address, and srv.Serve takes it.
For the version, write `var version = "dev"` outside of every function and answer with it in
/healthz.

## Stage 2: who waits for whom?
srv.Serve returns as soon as Shutdown is called, not when the last request is done. When main
returns, the program is gone, whatever still runs. So main has to wait for Shutdown, not for Serve.
Let Serve run in a goroutine, and let main wait for the signal.

## Stage 2: how long?
Shutdown waits until its context ends. The context of the signal has already ended, so make a new
one from context.Background() with a limit of 5 seconds. Shutdown returns an error when that time
was too short, and that is the case for code 1. Ask for the signal first of all.
