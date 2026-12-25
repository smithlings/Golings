// Command trip keeps the shared expenses of a journey and says who pays whom.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// file holds the list, in the folder where the program is started.
const file = "trip.json"

const usage = `usage:
  trip friend NAME
  trip paid NAME AMOUNT WHAT
  trip list
  trip undo
  trip settle`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "trip:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	command, args := args[0], args[1:]
	want, ok := map[string]int{"friend": 1, "paid": 3, "list": 0, "undo": 0, "settle": 0}[command]
	if !ok {
		return fmt.Errorf("there is no command %q\n%s", command, usage)
	}
	if len(args) != want {
		return fmt.Errorf("%s with %d arguments, want %d\n%s", command, len(args), want, usage)
	}
	trip, err := load(file)
	if err != nil {
		return err
	}
	switch command {
	case "list":
		for _, e := range trip.Expenses {
			fmt.Fprintf(out, "%-10s %9s  %s\n", e.Who, e.Amount, e.What)
		}
		return nil
	case "settle":
		payments := trip.Settle()
		for _, p := range payments {
			fmt.Fprintf(out, "%s pays %s %s\n", p.From, p.To, p.Amount)
		}
		if len(payments) == 0 {
			fmt.Fprintln(out, "All even")
		}
		return nil
	case "friend":
		err = trip.AddFriend(args[0])
	case "paid":
		var amount Cents
		if amount, err = ParseCents(args[1]); err == nil {
			err = trip.AddExpense(Expense{Who: args[0], Amount: amount, What: args[2]})
		}
	case "undo":
		err = trip.Undo()
	}
	if err != nil {
		return err
	}
	return save(file, trip)
}
