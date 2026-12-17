Hints for this exercise, from far to near. Take one at a time.

## Compare how the two values travel through Load

QUEUE_DEPTH takes effect and WORKERS does not, and no error is reported for
either. Do not read line by line for the cause: use the chapter README to
pick a tool that tells you what each name in Load refers to.

## Count the declarations of workers

There are two variables called workers in Load. The one that is returned and
the one that receives the value read from WORKERS are not the same variable,
because an inner declaration hides the outer one.

## Assign to the outer variable

Read WORKERS into a variable that is visible when Load returns, or assign to
the existing one instead of declaring a new one in the if statement. Do the
error check and the MaxWorkers check with that same variable.
