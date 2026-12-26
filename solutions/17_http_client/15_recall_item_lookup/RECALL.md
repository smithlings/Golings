10_errors/03_sentinel_errors

== compares only the outer error. errors.Is also looks at the errors wrapped
inside it, one after another. Use it even when nothing is wrapped today:
somebody will add context to the message one day, and with == that small
change breaks every caller without a compile error.
