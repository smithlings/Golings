05_slices/04_copy_clone

A slice header is a window onto an array it shares. Here the window was
handed out of a locked method, so the lock guarded the call while the
caller sorted and overwrote the roster's own data afterwards. A clone made
under the lock gives the caller memory of its own.
