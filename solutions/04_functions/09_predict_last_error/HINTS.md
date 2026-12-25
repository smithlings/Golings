Hints for this exercise, from far to near. Take one at a time.

## Follow the error of the last address

ask returns it. Write down the name of the variable it goes into, and where that
variable was declared. Then look at the return in the last line and do the same.

## Count how often err is declared

There are two variables with this name. The short statement in front of an if makes
new ones, as in 02_decisions/01_if_init. They end with the if.

## Write to the one that is returned

In the loop, assign to the err that already exists instead of declaring one. Then
think about an empty list: the loop never runs, so what does err hold at the end?
Whatever you gave it at the start.
