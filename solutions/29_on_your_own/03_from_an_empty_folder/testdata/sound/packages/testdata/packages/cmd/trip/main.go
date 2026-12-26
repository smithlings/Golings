// Sound: packages, a diary of events that only grows, and shares that are rounded along the list.
package main

import (
	"fmt"
	"os"

	"example.com/shares/internal/book"
	"example.com/shares/internal/share"
)

func main() {
	out, err := answer(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Print(out)
}

func answer(args []string) (string, error) {
	b, err := book.Open("journey.txt")
	if err != nil {
		return "", err
	}
	switch {
	case len(args) == 2 && args[0] == "friend":
		return "", b.Add("friend", args[1])
	case len(args) == 4 && args[0] == "paid":
		return "", b.Add("paid", args[1], args[2], args[3])
	case len(args) == 1 && args[0] == "undo":
		return "", b.Add("undo")
	case len(args) == 1 && args[0] == "list":
		out := ""
		for _, p := range b.Paid {
			out += fmt.Sprintf("%s: %s paid by %s\n", p.What, share.Money(p.Cents), p.Who)
		}
		return out, nil
	case len(args) == 1 && args[0] == "settle":
		spent := make([]int, len(b.Friends))
		for _, p := range b.Paid {
			spent[b.Index(p.Who)] += p.Cents
		}
		out := ""
		for _, m := range share.Moves(spent) {
			out += fmt.Sprintf("%s pays %s %s\n", b.Friends[m.From], b.Friends[m.To], share.Money(m.Cents))
		}
		if out == "" {
			out = "All even\n"
		}
		return out, nil
	}
	return "", fmt.Errorf("I know: friend NAME, paid NAME AMOUNT WHAT, list, undo, settle")
}
