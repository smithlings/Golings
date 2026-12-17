06_structs/02_shallow_copy

Move took the Plan by value and thought that made it a private copy. The
Module string was, but the Dirs slice shared its array with the caller, so
rewriting each path in the preview rewrote the real plan too. Cloning Dirs
before the loop gives the preview its own elements.
