05_slices/08_nil_vs_empty

Inside Go you hardly notice the difference: both slices have length 0, and
range and append work on both. It shows when the value leaves the program, and
a client that expects a list gets null. Type parameters change nothing about
this, a []T can be nil like any other slice.
