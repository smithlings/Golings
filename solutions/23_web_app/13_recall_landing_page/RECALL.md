12_goroutines/04_once

"If not loaded yet, load it" is a data race and runs the loader once per
request that arrives before the first one finishes. Here it shows up as a
lazily parsed template with a counter that proves it. sync.OnceValue runs
the parse once and gives every caller, including those that waited, the same
template.
