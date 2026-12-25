package members

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"testing"
	"testing/iotest"
)

// text writes the members one on each line, and after them the bad rows.
func text(members []Member, bad []RowError) string {
	var b strings.Builder
	for _, m := range members {
		fmt.Fprintf(&b, "%s %q, %d cents, %s, %q\n", m.Number, m.Name, m.FeeCents, m.Joined.Format("2006-01-02"), m.Note)
	}
	for _, e := range bad {
		if e.Last == e.Line {
			fmt.Fprintf(&b, "bad row in line %d\n", e.Line)
		} else {
			fmt.Fprintf(&b, "bad row in lines %d to %d\n", e.Line, e.Last)
		}
	}
	return b.String()
}

func check(t *testing.T, file, want string) []RowError {
	t.Helper()
	members, bad, err := Read(strings.NewReader(file))
	if err != nil {
		t.Fatalf("Read returned the error %v", err)
	}
	if got := text(members, bad); got != want {
		t.Errorf("Read found\n%s\nwant\n%s", got, want)
		for _, e := range bad {
			t.Logf("line %d: %v", e.Line, e.Err)
		}
	}
	return bad
}

func TestMembersFile(t *testing.T) {
	data, err := os.ReadFile("testdata/members.csv")
	if err != nil {
		t.Fatal(err)
	}
	check(t, string(data), `101 "Ada Berg", 1250 cents, 2019-03-01, ""
102 "Berg; Jonas", 1250 cents, 2019-03-01, "Pays by post.\nNo phone."
103 "Mara Lund", 800 cents, 2021-09-15, ""
105 "Kim \"Kiki\" Sato", 1999 cents, 2023-12-31, ""
bad row in line 7
bad row in line 9
`)
}

// The export of another club. It has other columns, in another order, and quotes
// around everything.
func TestAnotherClub(t *testing.T) {
	const file = "\ufeff\"Note\";\"Joined\";\"Phone\";\"Name\";\"Number\";\"Fee\"\r\n" +
		"\"\";\" 24.12.2020\";\"555 0101\";\"Ivo \";\"A-7\";\" 0,99 \"\r\n" +
		"\"two\n\nbreaks\";\"01.01.2000\";\"\";\"Bo\";\"007\";\"100\"\r\n" +
		"\r\n" +
		" ;;;;;\r\n;;\r\n" +
		"\"\";\"01.01.2000\";\"\";\"\";\"A-9\";\"5\"\r\n"
	check(t, file, `A-7 "Ivo", 99 cents, 2020-12-24, ""
007 "Bo", 10000 cents, 2000-01-01, "two\n\nbreaks"
bad row in line 9
`)
	check(t, "Number;Name;Fee;Joined;Note\n1;Ada;3,00;05.06.2007;no mark", `1 "Ada", 300 cents, 2007-06-05, "no mark"
`)
}

func TestBadRows(t *testing.T) {
	const good = "1;Ada;3,00;05.06.2007;"
	for _, tt := range []struct{ problem, row, column string }{
		{"no number", ";Ada;3,00;05.06.2007;", "Number"},
		{"no name", "2; ;3,00;05.06.2007;", "Name"},
		{"no fee", "2;Bo;;05.06.2007;", "Fee"},
		{"a fee with a point", "2;Bo;3.00;05.06.2007;", "Fee"},
		{"a fee with one digit after the comma", "2;Bo;3,5;05.06.2007;", "Fee"},
		{"a fee with three digits after the comma", "2;Bo;3,500;05.06.2007;", "Fee"},
		{"a fee below zero", "2;Bo;-3,00;05.06.2007;", "Fee"},
		{"a minus after the comma", "2;Bo;3,-5;05.06.2007;", "Fee"},
		{"a plus after the comma", "2;Bo;3,+5;05.06.2007;", "Fee"},
		{"a plus in front of the fee", "2;Bo;+3,00;05.06.2007;", "Fee"},
		{"nothing after the comma", "2;Bo;3,;05.06.2007;", "Fee"},
		{"nothing in front of the comma", "2;Bo;,50;05.06.2007;", "Fee"},
		{"a fee that is a little too large for an int", "2;Bo;92233720368547758,08;05.06.2007;", "Fee"},
		{"a fee that is far too large for an int", "2;Bo;184467440737095517,00;05.06.2007;", "Fee"},
		{"no date", "2;Bo;3,00;;", "Joined"},
		{"a day with one digit", "2;Bo;3,00;5.06.2007;", "Joined"},
		{"a day that does not exist", "2;Bo;3,00;31.06.2007;", "Joined"},
		{"month and day changed over", "2;Bo;3,00;06.25.2007;", "Joined"},
		{"a column too few", "2;Bo;3,00;05.06.2007", ""},
		{"a column too many", "2;Bo;3,00;05.06.2007;;", ""},
		{"a quote in the middle", `2;Bo "B" Lee;3,00;05.06.2007;`, ""},
	} {
		t.Run(tt.problem, func(t *testing.T) {
			line := `1 "Ada", 300 cents, 2007-06-05, ""` + "\n"
			bad := check(t, strings.Join([]string{"Number;Name;Fee;Joined;Note", good, tt.row, good, ""}, "\r\n"), line+line+"bad row in line 3\n")
			if len(bad) == 1 && (bad[0].Err == nil || !strings.Contains(bad[0].Err.Error(), tt.column)) {
				t.Errorf("the row %s has the error %v, which does not name the column %s", tt.row, bad[0].Err, tt.column)
			}
		})
	}
}

// A bad quote can cost more than its own row. The treasurer has to hear of it.
func TestWrongQuotesTakeMoreLines(t *testing.T) {
	const ada, bo = "1;Ada;3;05.06.2007;\n", "2;Bo;3;05.06.2007;\n"
	line := `1 "Ada", 300 cents, 2007-06-05, ""` + "\n"
	for _, tt := range []struct{ problem, rows, want string }{
		{"a quote in line 3 is never closed", ada + "3;\"Kim;3;05.06.2007;\n" + bo + bo,
			line + "bad row in lines 3 to 5\n"},
		{"the quote is in the last line", ada + "3;\"Kim;3;05.06.2007;", line + "bad row in line 3\n"},
		{"a quote in line 2 is closed by the one in line 4", "3;\"Kim;3;05.06.2007;\n" + bo + "4;\"Jo\";3;05.06.2007;\n" + ada,
			line + "bad row in lines 2 to 4\n"},
		{"a name goes over three lines, and its last quote is wrong", "3;\"Kim\nSato\nLund\" x;3;05.06.2007;\n" + ada,
			line + "bad row in lines 2 to 4\n"},
		{"a quote in line 2 is closed by a stray one in line 4", "3;\"Kim;3;05.06.2007;\n" + bo + "4;Jo\";3;05.06.2007;;;\n" + ada,
			line + "bad row in lines 2 to 4\n"},
		{"the number is missing, and a quote in line 2 is never closed", ";\"Kim;3;05.06.2007;\n" + ada + bo,
			"bad row in lines 2 to 4\n"},
		{"the fee is wrong, and the note ends with a line break", "3;Kim;?;05.06.2007;\"a\nb\n\"\n" + ada,
			line + "bad row in lines 2 to 4\n"},
		{"there is a column too few, and the last one goes over two lines", "3;Kim;3;\"05.06.2007\n\"\n" + ada,
			line + "bad row in lines 2 to 3\n"},
		{"there is a column too many, and it starts with a line break", "3;Kim;3;05.06.2007;\"a\nb\";\"\nx\"\n" + ada,
			line + "bad row in lines 2 to 4\n"},
		{"the fee is wrong, and the note goes over two lines", "3;Kim;?;05.06.2007;\"a\nb\"\n" + ada,
			line + "bad row in lines 2 to 3\n"},
	} {
		t.Run(tt.problem, func(t *testing.T) {
			check(t, "Number;Name;Fee;Joined;Note\n"+tt.rows, tt.want)
		})
	}
}

func TestLargestFee(t *testing.T) {
	const largest = uint64(math.MaxInt)
	rows := fmt.Sprintf("Number;Name;Fee;Joined;Note\n1;Ada;%d,%02d;05.06.2007;\n2;Bo;%d,%02d;05.06.2007;\n",
		largest/100, largest%100, (largest+1)/100, (largest+1)%100)
	check(t, rows, fmt.Sprintf("1 \"Ada\", %d cents, 2007-06-05, \"\"\nbad row in line 3\n", largest))
}

func TestSameNumberTwice(t *testing.T) {
	check(t, "Number;Name;Fee;Joined;Note\n1;Ada;3;05.06.2007;\n1;Bo;4;05.06.2007;\n", `1 "Ada", 300 cents, 2007-06-05, ""
1 "Bo", 400 cents, 2007-06-05, ""
`)
}

// A connection may hand out a file in very small pieces.
func TestOneByteAtATime(t *testing.T) {
	members, bad, err := Read(iotest.OneByteReader(strings.NewReader("\ufeffNumber;Name;Fee;Joined;Note\n1;Ada;3;05.06.2007;\n")))
	if err != nil || len(members) != 1 || len(bad) != 0 {
		t.Errorf("the file came byte by byte: Read found %d members, %d bad rows and the error %v, want 1 member", len(members), len(bad), err)
	}
}

func TestFileThatCannotBeUsed(t *testing.T) {
	broken := errors.New("the disk was unplugged")
	const start = "Number;Name;Fee;Joined;Note\n1;Ada;3,00;05.06.2007;\n2;Bo;3"
	for _, tt := range []struct {
		problem string
		r       io.Reader
		want    string
	}{
		{"an empty file", strings.NewReader(""), ""},
		{"no column Fee", strings.NewReader("Number;Name;Joined;Note\n1;Ada;05.06.2007;\n"), "Fee"},
		{"a reader that fails half way", io.MultiReader(strings.NewReader(start), iotest.ErrReader(broken)), broken.Error()},
	} {
		// A loop that never ends would fill the memory, so r stops it.
		members, bad, err := Read(&limited{r: tt.r})
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: Read returned the error %v, want one that contains %q", tt.problem, err, tt.want)
		}
		if len(members)+len(bad) > 0 {
			t.Errorf("%s: Read returned an error, and with it\n%s", tt.problem, text(members, bad))
		}
	}
}

// limited panics if somebody goes on reading after an error.
type limited struct {
	r      io.Reader
	errors int
}

func (l *limited) Read(p []byte) (int, error) {
	n, err := l.r.Read(p)
	if err != nil {
		if l.errors++; l.errors > 100 {
			panic("Read got an error from r, and it went on reading from r 100 times")
		}
	}
	return n, err
}
