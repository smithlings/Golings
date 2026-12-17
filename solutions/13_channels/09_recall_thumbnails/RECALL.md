10_errors/05_handle_once

A worker logged the failure and returned it, and the function collecting the
results logged it again. With a pool the duplicate lines also arrive in
whatever order the workers finish, which makes the log harder to read. The
fix is the same as before: the lower layer returns the error with context,
and only Run, which sees the whole batch, logs it.
