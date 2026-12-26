Hints for this exercise, from far to near. Take one at a time.

## Run the greeting
Build the tree and run the command from the test. Check which of the things
the header asks for even happens.

## Commands must be attached, and output goes through cmd
A child command does nothing until it is added to the root. Writing with
fmt.Println goes to the process stdout, not to what SetOut set, and a missing
argument panics on args[0] unless cobra checks the count.

## Three small changes
Call root.AddCommand with greet before returning. Give greet an Args
validator for exactly one argument, and print with Fprintln to
cmd.OutOrStdout().
