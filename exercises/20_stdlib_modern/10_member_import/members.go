// I AM NOT DONE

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
	"io"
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
	return nil, nil, nil
}
