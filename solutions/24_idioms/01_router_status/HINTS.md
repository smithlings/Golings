Hints for this exercise, from far to near. Take one at a time.

## Run the table and see which inputs get the wrong status

Compare the failing paths with the forms the doc comment says count. Then
look at the lines that throw a result away with an underscore.

## Read what the second results mean

go doc strings.CutPrefix and strconv.Atoi say what each returns, and what
the second result tells you. Code after the call must look at it before it
trusts the first result.

## Use the results, and a switch for the method

Check the ok from CutPrefix, and the error from Atoi, before you decide the
id is valid. Only then compare it with the range. Replace the chain of !=
with a switch listing the allowed methods.
