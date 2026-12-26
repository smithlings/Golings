12_goroutines/04_once

"If it is not there yet, make it" is two steps, and other goroutines can run
between them. sync.OnceValue makes one step of it: the first caller does the
work, the others wait and get the same result. For a template this small there
is an even simpler way, a package variable that is parsed when the program
starts.
