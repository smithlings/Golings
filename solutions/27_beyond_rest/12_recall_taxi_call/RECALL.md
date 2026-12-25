20_stdlib_modern/02_durations

A time.Duration counts nanoseconds, and a conversion does not ask what your number
counted. The compiler is content with time.Duration(5). A number that comes from
a contract, a file or a flag needs its unit at the conversion, and its unit in its name:
wait_seconds is what made the mistake visible here.
