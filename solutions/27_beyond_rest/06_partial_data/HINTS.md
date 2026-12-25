Hints for this exercise, from far to near. Take one at a time.

## An error next to data

Ask throws the data away as soon as there is one error. Tonight then has nothing to
show. Follow the answer in the header through both functions and note where the
Saturn show gets lost.

## Ask returns both

There are four cases: data or none, and errors or none. When there are errors, return a
*QueryError with whatever data came, and the zero value of T when none did.
Only when both are missing is it the error with the status.

## Tonight decides what it can live without

An error of Ask is no reason to stop when the shows are there. `data.Shows` is nil when
they did not come. An evening without shows is a list too, an empty one. Stop only if
there is an error and no list.

## Two reasons for a null guide

Either there is no guide, or the name did not come. The paths tell them apart. Get the
*QueryError out of err with errors.AsType or errors.As, and look for an error whose
Path begins with "guide". The path may go on after that, and may also be empty, so check
its length before you read Path[0].
