//go:build stage3

// Stage 3 of 3. A big club now runs the program on two servers with one database, and after a
// power cut both start at the same moment. Each step still runs only once, and the program
// starts on both: neither Migrate returns an error only because the other one was faster.
// When Migrate returns nil, the database is up to date. All steps here are short. If one can
// take longer than five seconds, the second server needs a longer wait.
// During an update, one of them can still be the older program, with fewer steps in its list.
// If the database is ahead of the list, Migrate changes nothing and returns nil.
//
// PostgreSQL does not lock the whole database for a transaction. The tool golang-migrate takes
// an extra lock there, for all steps together.

package migrations

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestOlderProgram(t *testing.T) {
	file := newClubFile(t)
	clubStarts(t, file, clubSteps)
	for n := 4; n >= 0; n-- {
		clubStarts(t, file, clubSteps[:n])
		wantClubSteps(t, file, fmt.Sprintf("a program with 5 steps has run, and then an older one with %d. After that", n), 5)
	}
	clubStarts(t, file, clubSteps)
	wantClubSteps(t, file, "the newest program has started again. After that", 5)
}

// A second program runs from start to end just before one of the statements of Migrate: first
// one that does all the steps, and then an older one that does step 3 and leaves two. Each statement has its turn, unless Migrate holds the lock by then:
// the second program could not write anything there.
func TestOtherServerIsFaster(t *testing.T) {
	for _, tt := range []struct{ before, others int }{{0, 5}, {2, 3}} {
		for n, more := 1, true; more; n++ {
			more = otherServerIsFaster(t, tt.before, tt.others, n)
		}
	}
}

// otherServerIsFaster lets a program with others steps run just before statement n.
func otherServerIsFaster(t *testing.T, before, others, n int) (more bool) {
	t.Helper()
	file := newClubFile(t)
	clubStarts(t, file, clubSteps[:before])
	var after string
	line := &clubLine{file: file, at: n}
	line.call = func(statement string) {
		if clubIsLocked(t, file) {
			return
		}
		after = strings.Join(strings.Fields(statement), " ")
		if out, code := runClubProgram(t, file, "CLUB_STEPS="+strconv.Itoa(others)); code != 0 {
			t.Errorf("a second server started while the first was at statement %d (%s), and it ended with code %d: %s", n, after, code, out)
		}
	}
	err := Migrate(t.Context(), openClub(t, line), clubSteps)
	if after != "" {
		when := fmt.Sprintf("the database had %d steps, and a second server did the steps up to %d just before statement %d of the first one (%s)", before, others, n, after)
		if err != nil {
			t.Fatalf("%s. Migrate of the first one returned %v, want nil", when, err)
		}
		wantClubSteps(t, file, when+". After that", 5)
	}
	noOwnLock(t, err)
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return line.seen >= n && !t.Failed()
}

// clubIsLocked says whether somebody has the lock for writing.
func clubIsLocked(t *testing.T, file string) bool {
	t.Helper()
	db, err := sql.Open("sqlite", file+"?_txlock=immediate&_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tx, err := db.BeginTx(t.Context(), nil)
	if err != nil {
		return true
	}
	return tx.Rollback() != nil
}

func TestFourServersAtOnce(t *testing.T) {
	for range 3 {
		file := newClubFile(t)
		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				if out, code := runClubProgram(t, file); code != 0 {
					t.Errorf("four servers started at the same moment, and one ended with code %d: %s", code, out)
				}
			})
		}
		wg.Wait()
		wantClubSteps(t, file, "four servers started at the same moment. After that", 5)
	}
}
