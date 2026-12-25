// Wrong: drops the spaces first and counts the line breaks of the last column after that. A break at the end of a note is gone by then.

package members

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

type Member struct {
	Number   string
	Name     string
	FeeCents int
	Joined   time.Time
	Note     string
}

type RowError struct {
	Line int
	Last int
	Err  error
}

func Read(r io.Reader) ([]Member, []RowError, error) {
	in := bufio.NewReader(r)
	if mark, _ := in.Peek(3); string(mark) == "\ufeff" {
		in.Discard(3)
	}
	rows := csv.NewReader(in)
	rows.Comma = ';'
	rows.FieldsPerRecord = -1
	head, err := rows.Read()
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
		row, err := rows.Read()
		if err == io.EOF {
			return members, bad, nil
		}
		if quotes, ok := errors.AsType[*csv.ParseError](err); ok {
			bad = append(bad, RowError{quotes.StartLine, quotes.Line, err})
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		empty := true
		for i := range row {
			row[i] = strings.TrimSpace(row[i])
			empty = empty && row[i] == ""
		}
		if empty {
			continue
		}
		line, _ := rows.FieldPos(0)
		last := endOf(rows, row)
		if len(row) != len(head) {
			bad = append(bad, RowError{line, last, fmt.Errorf("%d columns, want %d", len(row), len(head))})
			continue
		}
		m := Member{Number: row[at["Number"]], Name: row[at["Name"]], Note: row[at["Note"]]}
		if m.Number == "" {
			err = errors.New("Number is empty")
		} else if m.Name == "" {
			err = errors.New("Name is empty")
		} else if m.FeeCents, err = cents(row[at["Fee"]]); err != nil {
			err = fmt.Errorf("Fee: %w", err)
		} else if m.Joined, err = time.Parse("02.01.2006", row[at["Joined"]]); err != nil {
			err = fmt.Errorf("Joined: %w", err)
		}
		if err != nil {
			bad = append(bad, RowError{line, last, err})
			continue
		}
		members = append(members, m)
	}
}

func cents(s string) (int, error) {
	whole, rest, comma := strings.Cut(s, ",")
	if !comma {
		rest = "00"
	}
	if len(rest) != 2 || whole == "" || strings.Trim(whole+rest, "0123456789") != "" {
		return 0, fmt.Errorf("%q is not an amount", s)
	}
	n, err := strconv.ParseInt(whole+rest, 10, strconv.IntSize)
	if err != nil || n > math.MaxInt {
		return 0, fmt.Errorf("%q is too large", s)
	}
	return int(n), nil
}

func endOf(rows *csv.Reader, row []string) int {
	n := len(row) - 1
	line, _ := rows.FieldPos(n)
	return line + strings.Count(row[n], "\n")
}
