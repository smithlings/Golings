Hints for this exercise, from far to near. Take one at a time.

## Clone the bundle outside this repo, and look at the tags

The bundle is a normal repository of 40 commits. v1.0 printed the right
total and the newest commit does not. Check out the newest and run `go run .
march.csv` to see the wrong total for yourself.

## Let git do the binary search

git bisect takes a good and a bad commit and checks out the one in the
middle each time. `git bisect run` does it without you, given a command that
exits 0 for good, 1 for bad and 125 for a commit that cannot be tested.

## Make the command decide, then read the subject

The command should build and run the tool and compare its output with the
right total, and exit 125 if the build fails. When git names the first bad
commit, copy its subject line, not its hash, alone into ANSWER.
