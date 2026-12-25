// Sound: two text files, a table made by tabwriter, and payments from each friend to the next.

// Command trip keeps the friends in one file and the expenses in another.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
)

const (
	friendsFile  = "friends.txt"
	expensesFile = "expenses.txt"
)

var (
	word   = regexp.MustCompile(`^\S+$`)
	amount = regexp.MustCompile(`^\d+(\.\d{1,2})?$`)
	text   = regexp.MustCompile(`^[^\r\n]+$`)
)

type expense struct {
	who, what string
	cents     int
}

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	friends, err := readFriends()
	if err != nil {
		return err
	}
	expenses, err := readExpenses(friends)
	if err != nil {
		return err
	}
	switch command := strings.Join(args[:min(1, len(args))], ""); {
	case command == "friend" && len(args) == 2:
		if err := newFriend(friends, args[1]); err != nil {
			return err
		}
		return write(friendsFile, append(friends, args[1]))
	case command == "paid" && len(args) == 4:
		e, err := newExpense(friends, args[1], args[2], args[3])
		if err != nil {
			return err
		}
		return writeExpenses(append(expenses, e))
	case command == "undo" && len(args) == 1:
		if len(expenses) == 0 {
			return errors.New("there is no expense to undo")
		}
		return writeExpenses(expenses[:len(expenses)-1])
	case command == "list" && len(args) == 1:
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		for i, e := range expenses {
			fmt.Fprintf(w, "%d.\t%s\t%s\t%s\n", i+1, e.who, money(e.cents), e.what)
		}
		return w.Flush()
	case command == "settle" && len(args) == 1:
		settle(friends, expenses)
		return nil
	}
	return fmt.Errorf("cannot do %q, only: friend NAME, paid NAME AMOUNT WHAT, undo, list, settle", args)
}

func newFriend(friends []string, name string) error {
	if !word.MatchString(name) {
		return fmt.Errorf("the name %q is not one word", name)
	}
	if slices.Contains(friends, name) {
		return fmt.Errorf("there is a %s already", name)
	}
	return nil
}

func newExpense(friends []string, who, much, what string) (expense, error) {
	if !slices.Contains(friends, who) {
		return expense{}, fmt.Errorf("who is %q?", who)
	}
	if !amount.MatchString(much) {
		return expense{}, fmt.Errorf("the amount %q does not look like 12.50", much)
	}
	whole, part, _ := strings.Cut(much, ".")
	cents, err := strconv.Atoi(whole + (part + "00")[:2])
	if err != nil || cents < 1 || cents > 1000000 {
		return expense{}, fmt.Errorf("the amount %s is not from 0.01 to 10000", much)
	}
	if !text.MatchString(what) {
		return expense{}, fmt.Errorf("say in one line what it was for, not %q", what)
	}
	return expense{who, what, cents}, nil
}

func money(cents int) string { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }

// settle goes through the friends once. Each one hands on what is too much or too
// little so far to the next one.
func settle(friends []string, expenses []expense) {
	total, even := 0, true
	spent := map[string]int{}
	for _, e := range expenses {
		spent[e.who] += e.cents
		total += e.cents
	}
	carry := 0
	for i, f := range friends {
		share := total / len(friends)
		if i < total%len(friends) {
			share++
		}
		carry += spent[f] - share
		switch {
		case carry > 0:
			fmt.Println(friends[i+1], "pays", f, money(carry))
		case carry < 0:
			fmt.Println(f, "pays", friends[i+1], money(-carry))
		}
		even = even && carry == 0
	}
	if even {
		fmt.Println("All even")
	}
}

func readFriends() (friends []string, err error) {
	lines, err := read(friendsFile)
	for _, line := range lines {
		if err := newFriend(friends, line); err != nil {
			return nil, fmt.Errorf("%s is damaged: %w", friendsFile, err)
		}
		friends = append(friends, line)
	}
	return friends, err
}

// readExpenses reads lines such as "Ana 12.50 bread". Only what it was for can have spaces.
func readExpenses(friends []string) (expenses []expense, err error) {
	lines, err := read(expensesFile)
	for _, line := range lines {
		parts := append(strings.SplitN(line, " ", 3), "", "")
		e, err := newExpense(friends, parts[0], parts[1], parts[2])
		if err != nil {
			return nil, fmt.Errorf("%s is damaged: %w", expensesFile, err)
		}
		expenses = append(expenses, e)
	}
	return expenses, err
}

func writeExpenses(expenses []expense) error {
	var lines []string
	for _, e := range expenses {
		lines = append(lines, e.who+" "+money(e.cents)+" "+e.what)
	}
	return write(expensesFile, lines)
}

func read(file string) ([]string, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) || err == nil && len(data) == 0 {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n"), err
}

func write(file string, lines []string) error {
	data := strings.Join(lines, "\n")
	if data != "" {
		data += "\n"
	}
	if err := os.WriteFile(file+"~", []byte(data), 0o644); err != nil {
		return err
	}
	return os.Rename(file+"~", file)
}
