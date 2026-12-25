06_structs/02_shallow_copy

A function that takes a struct by value looks safe, because it cannot change
the caller's fields. That promise ends at every slice, map and pointer inside
the struct. Before you write through such a field, make a copy of what it
points to. It matters most in a preview, which should change nothing.
