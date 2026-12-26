// Wrong: "3,+5" becomes 3.05, "+3,00" is an amount, and 184467440737095517,00 becomes a small one.

package members

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// Member is one member of the club.
type Member struct {
	Number   string
	Name     string
	FeeCents int
	Joined   time.Time
	Note     string
}

// RowError says what is wrong with one row.
type RowError struct {
	Line int
	Last int
	Err  error
}

// Read reads the members from an exported spreadsheet.
func Read(r io.Reader) ([]Member, []RowError, error) {
	br := bufio.NewReader(r)
	if mark, _ := br.Peek(3); string(mark) == "\ufeff" {
		br.Discard(3)
	}
	cr := csv.NewReader(br)
	cr.Comma = ';'
	cr.FieldsPerRecord = -1
	head, err := cr.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("first line: %w", err)
	}
	at := map[string]int{}
	for i, name := range head {
		at[strings.TrimSpace(name)] = i
	}
	for _, name := range []string{"Number", "Name", "Fee", "Joined", "Note"} {
		if _, ok := at[name]; !ok {
			return nil, nil, fmt.Errorf("no column %s", name)
		}
	}
	var members []Member
	var bad []RowError
	for {
		row, err := cr.Read()
		if err == io.EOF {
			return members, bad, nil
		}
		if row != nil && strings.TrimSpace(strings.Join(row, "")) == "" { // with any number of columns
			continue
		}
		if pe, ok := errors.AsType[*csv.ParseError](err); ok {
			bad = append(bad, RowError{pe.StartLine, pe.Line, pe.Err})
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		line, _ := cr.FieldPos(0)
		if len(row) != len(head) {
			bad = append(bad, RowError{line, line, fmt.Errorf("%d columns, want %d", len(row), len(head))})
			continue
		}
		m, err := member(func(name string) string { return strings.TrimSpace(row[at[name]]) })
		if err != nil {
			bad = append(bad, RowError{line, line, err})
			continue
		}
		members = append(members, m)
	}
}

func member(get func(string) string) (Member, error) {
	m := Member{Number: get("Number"), Name: get("Name"), Note: get("Note")}
	if m.Number == "" {
		return m, errors.New("Number is empty")
	}
	if m.Name == "" {
		return m, errors.New("Name is empty")
	}
	var err error
	if m.FeeCents, err = cents(get("Fee")); err != nil {
		return m, fmt.Errorf("Fee: %w", err)
	}
	if m.Joined, err = time.Parse("02.01.2006", get("Joined")); err != nil {
		return m, fmt.Errorf("Joined: %w", err)
	}
	return m, nil
}

func cents(s string) (int, error) {
	whole, part, ok := strings.Cut(s, ",")
	if !ok {
		part = "00"
	}
	euros, err := strconv.Atoi(whole)
	if err != nil || euros < 0 {
		return 0, fmt.Errorf("%q is not an amount", s)
	}
	rest, err := strconv.Atoi(part)
	if err != nil || rest < 0 || len(part) != 2 {
		return 0, fmt.Errorf("%q is not an amount", s)
	}
	return euros*100 + rest, nil
}
