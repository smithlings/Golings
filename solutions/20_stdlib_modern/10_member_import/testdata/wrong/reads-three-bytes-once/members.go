// Wrong: one Read may return a single byte, and then the mark is not recognised.

package members

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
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
	first := make([]byte, len(byteOrderMark))
	n, err := r.Read(first)
	if err != nil {
		return nil, nil, fmt.Errorf("read the first line: %w", err)
	}
	if string(first[:n]) != byteOrderMark {
		r = io.MultiReader(bytes.NewReader(first[:n]), r)
	}
	rows := csv.NewReader(r)
	rows.Comma = ';'

	header, err := rows.Read() // also fixes the number of columns
	if err != nil {
		return nil, nil, fmt.Errorf("read the first line: %w", err)
	}
	index := map[string]int{}
	for _, name := range columns {
		i := slices.IndexFunc(header, func(h string) bool { return strings.TrimSpace(h) == name })
		if i < 0 {
			return nil, nil, fmt.Errorf("the first line has no column %s", name)
		}
		index[name] = i
	}

	var members []Member
	var bad []RowError
	for {
		row, err := rows.Read()
		if err == io.EOF {
			return members, bad, nil
		}
		// With wrong quotes, row has only the columns before the mistake.
		complete := err == nil || errors.Is(err, csv.ErrFieldCount)
		if complete && strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		if wrong, ok := errors.AsType[*csv.ParseError](err); ok {
			last := wrong.Line
			if complete {
				last = lastLine(rows, row)
			}
			bad = append(bad, RowError{wrong.StartLine, last, wrong.Err})
			continue
		}
		if err != nil { // not about this row, and it would come again
			return nil, nil, fmt.Errorf("read the members: %w", err)
		}
		m, err := parse(func(column string) string { return strings.TrimSpace(row[index[column]]) })
		if err != nil {
			line, _ := rows.FieldPos(0)
			bad = append(bad, RowError{line, lastLine(rows, row), err})
			continue
		}
		members = append(members, m)
	}
}

// lastLine returns the line on which row, the last one from rows, ends.
func lastLine(rows *csv.Reader, row []string) int {
	last := len(row) - 1
	line, _ := rows.FieldPos(last)
	return line + strings.Count(row[last], "\n")
}

const byteOrderMark = "\ufeff"

var columns = []string{"Number", "Name", "Fee", "Joined", "Note"}

// parse makes a Member of a row. value returns the text in a column.
func parse(value func(column string) string) (Member, error) {
	m := Member{Number: value("Number"), Name: value("Name"), Note: value("Note")}
	if m.Number == "" {
		return Member{}, errors.New("Number is empty")
	}
	if m.Name == "" {
		return Member{}, errors.New("Name is empty")
	}
	var err error
	if m.FeeCents, err = parseCents(value("Fee")); err != nil {
		return Member{}, fmt.Errorf("Fee: %w", err)
	}
	if m.Joined, err = time.Parse("02.01.2006", value("Joined")); err != nil {
		return Member{}, fmt.Errorf("Joined: %w", err)
	}
	return m, nil
}

// parseCents reads an amount such as 12 or 12,50.
func parseCents(s string) (int, error) {
	whole, cents, ok := strings.Cut(s, ",")
	if !ok {
		cents = "00"
	}
	// ParseUint also refuses a sign, in both parts.
	w, err1 := strconv.ParseUint(whole, 10, 31)
	c, err2 := strconv.ParseUint(cents, 10, 31)
	if err1 != nil || err2 != nil || len(cents) != 2 {
		return 0, fmt.Errorf("%q is not an amount such as 12 or 12,50", s)
	}
	return int(w)*100 + int(c), nil
}
