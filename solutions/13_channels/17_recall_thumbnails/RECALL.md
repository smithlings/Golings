10_errors/05_handle_once

The function that can decide what to do about an error is the one that logs
it. Every function below adds context and returns it. With several workers the
double lines are worse than before: they arrive mixed with those of other
jobs, and one failure looks like two.
