Hints for this exercise, from far to near. Take one at a time.

## Cut one piece, rerun, keep or undo

Pick one function or branch, delete it, and rerun the first test. If it
still passes, the bug is still alive and the cut was safe. If it fails, put
the code back: you just cut part of the cause.

## Start with what the symptom cannot depend on

The symptom is about the batches handed back. Ask which steps decide only
which IDs are in the list, and which step decides how the list is split up.
You do not have to understand the bug, only keep it.

## Keep Export's signature, and cut the helpers it no longer calls

As pieces go, the functions and the type they used become unused, and so do
the imports. Remove those as well, and let a simplified Export pass its
input straight to what remains. The goal is 25 lines of code.
