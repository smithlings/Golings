// The treasurer of a sports club keeps the members in a spreadsheet. She exports it
// to a file, testdata/members.csv, and the club's program reads it. Nobody can change
// how the spreadsheet writes, and people make mistakes when they type.
//
// In many countries 12,50 is an amount, so the comma cannot separate the columns, and
// the spreadsheet takes a semicolon.
//
// Open the file in an editor first. Then look at its first line with a program that
// shows every byte, such as xxd or od -c. The two do not show the same.
//
// Done when: Read
//
//   - finds the columns Number, Name, Fee, Joined and Note by the names in the first
//     line, in any order. No name comes twice. Other columns do not matter. An export
//     from another program may start without what xxd showed you.
//   - returns a Member for every good row, in the order of the file. A fee is written
//     as 12 or as 12,50, with digits only, a date as 31.12.2026 or 05.06.2026. Spaces
//     around a value are dropped. Note may be empty. Two rows with the same Number are
//     two members: Read does not compare rows.
//   - returns a RowError for every other row, and goes on with the next one. A row is
//     bad if Number or Name is empty, if a fee or a date cannot be read or a fee is
//     too large for an int, if it has too few or too many columns, or if its quotes
//     are wrong. Err contains the name of the column if there is one to blame.
//   - puts into Line the line on which the row starts, as an editor counts, so that the
//     treasurer finds it. The first line of the file is 1.
//   - puts into Last the last line that was read as part of the row. Often that is
//     Line. But a quote that is opened and not closed takes the lines after it along,
//     up to the next quote or to the end of the file. There may be good members in
//     them, and without Last nobody would notice that they are gone.
//   - skips rows in which every column is empty, however many columns they have.
//   - returns an error, and nothing else, if one of the five columns is missing or if
//     reading from r fails.
package members

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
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
	buf := bufio.NewReader(r)
	if mark, _ := buf.Peek(len(byteOrderMark)); string(mark) == byteOrderMark {
		buf.Discard(len(byteOrderMark))
	}
	rows := csv.NewReader(buf)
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
	w, err1 := strconv.ParseUint(whole, 10, 64)
	c, err2 := strconv.ParseUint(cents, 10, 64)
	if err1 != nil || err2 != nil || len(cents) != 2 {
		return 0, fmt.Errorf("%q is not an amount such as 12 or 12,50", s)
	}
	if w > (math.MaxInt-c)/100 { // before the multiplication, which would not complain
		return 0, fmt.Errorf("%q is too large", s)
	}
	return int(w*100 + c), nil
}
