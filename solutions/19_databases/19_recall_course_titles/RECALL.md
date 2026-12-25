05_slices/02_make_capacity

The second number of make is the length: elements that exist and hold the zero
value. The third is the capacity: room for elements that do not exist yet.
With append you want length 0. If you want the length, fill the slice with
out[i] = title instead. Both are fine, only mixing them is not.
