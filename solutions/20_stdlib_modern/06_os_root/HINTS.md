Hints for this exercise, from far to near. Take one at a time.

## Try a name that climbs out
Run the test and look at which names are read when they should be refused.

## Join does not confine
filepath.Join only cleans a path, so .. and absolute names can end up outside
dir. os.Root opens a directory and refuses any operation whose path would
leave it.

## Open a Root on dir and read through it
Open the directory with os.OpenRoot and defer closing it. Then call ReadFile
on the root with name, so the refusal comes from the root and not from your
own checks.
