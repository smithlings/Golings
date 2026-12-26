Ask for one hint at a time. They say how to look, never which verdict is right.

## List the variables that two goroutines can reach
For each one, write down who writes it and who reads it. Then look for what keeps
those moments apart: a lock, an atomic, a Wait, or nothing.

## Stop one goroutine in the worst place
Pick the slowest line, freeze one goroutine there and let a second one run through
the whole function. What does the second one see, and does it have to wait?

## Say when each goroutine ends
Every go statement and every wg.Go starts something. Say what ends it, who waits
for it, and what happens to the program in the meantime.
