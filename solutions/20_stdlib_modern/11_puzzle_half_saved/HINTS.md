Hints for this exercise, from far to near. Take one at a time.

## Leave the old file alone

As long as you write into the old file, there is a moment when it is neither old nor new.
So where else could the bytes go first?

## The one step

Read the list of functions in the package os and ask of each: does it move bytes, or does it
only change which file a name stands for? One of the second kind replaces what was there
before. Deleting the old file first is one step too many: read the documentation on what
happens when the target exists.

## It works, and a test about two Saves or a dead program fails

Then the name of your unfinished file is the same each time. Package os has a function that
finds a free name. It takes a folder, and an empty one means the folder for temporary files.
filepath.Dir gives you the right one, also for a path without a folder.

## Clean up on every way out

Count the returns after the file was created. defer covers all of them. And look at the
permissions of the file that you got: they are not 0644. Then look at the writer that you
hand to write: if write ignores an error, who remembers it? A small io.Writer of your own
can, and bufio.Writer does.
