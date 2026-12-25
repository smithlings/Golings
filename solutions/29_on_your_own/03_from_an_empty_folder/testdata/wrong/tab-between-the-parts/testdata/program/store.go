// Wrong: puts a tab between the parts of an expense, and cannot read its own file when WHAT has one.

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

func load(path string) (*Trip, error) {
	t := &Trip{}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return t, nil
	}
	if err != nil {
		return nil, err
	}
	for i, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		p := strings.Split(line, "\t")
		err := errors.New("not a line of trip")
		switch {
		case len(p) == 2 && p[0] == "friend":
			err = t.AddFriend(p[1])
		case len(p) == 4 && p[0] == "paid":
			var c Cents
			if c, err = ParseCents(p[2]); err == nil {
				err = t.AddExpense(Expense{p[1], c, p[3]})
			}
		}
		if err != nil {
			return nil, fmt.Errorf("%s, line %d: %w", path, i+1, err)
		}
	}
	return t, nil
}

func save(path string, t *Trip) error {
	var b strings.Builder
	for _, f := range t.Friends {
		fmt.Fprintf(&b, "friend\t%s\n", f)
	}
	for _, e := range t.Expenses {
		fmt.Fprintf(&b, "paid\t%s\t%s\t%s\n", e.Who, e.Amount, e.What)
	}
	if err := os.WriteFile(path+".new", []byte(b.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}
