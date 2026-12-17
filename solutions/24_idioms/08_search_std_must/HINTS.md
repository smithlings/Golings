Hints for this exercise, from far to near. Take one at a time.

## Let grep list the files, then count packages

The standard library source is under GOROOT/src. The command in doc.go shows
how to search it. Find every file that has a line starting with `func Must`.

## Filter what does not count

Test files, internal, vendor, cmd and testdata do not count. The answer
counts packages, so several hits in one directory add one, not several.

## Turn file paths into directories

grep with -r and -l, limited to .go files, prints the files. Remove the file
names to leave the directories, remove duplicates, and count the lines left.
Write only that number on the first line of ANSWER.
