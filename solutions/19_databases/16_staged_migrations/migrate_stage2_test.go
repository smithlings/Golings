//go:build stage2

// Stage 2 of 3. In one club, somebody pulled the plug while the program was starting. One step
// had made its table and not yet filled it. Since then the program does not start:
// "table diary already exists".
// From now on a step happens as a whole or not at all, whatever stops it: an error of its
// second statement, a ctx that ends, or a program that dies. The steps before it still stay
// done, and the next Migrate goes on from there. No step begins or ends a transaction in its
// SQL.
//
// SQLite can take back a CREATE TABLE or an ALTER TABLE, and so can PostgreSQL. MySQL cannot:
// there each of them is final at once, so people write one change per step.

package migrations

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"modernc.org/sqlite"
)

// halfStep fails in its last statement.
const halfStep = `CREATE TABLE diary (note TEXT NOT NULL);
	UPDATE plots SET cents = 1;
	INSERT INTO sheds VALUES ('blue');`

func TestSecondHalfFails(t *testing.T) {
	file := newClubFile(t)
	broken := slices.Clone(clubSteps)
	broken[3].SQL = halfStep
	db := openClub(t, &clubLine{file: file})
	for _, try := range []string{"first", "second"} {
		err := Migrate(t.Context(), db, broken)
		noOwnLock(t, err)
		if err == nil || !strings.Contains(err.Error(), "sheds") {
			t.Fatalf("the last statement of step 4 fails because there is no table sheds, and the %s Migrate returned %v, want this reason", try, err)
		}
		clubIsIdle(t, db)
		wantClubSteps(t, file, "the last statement of step 4 failed. After the "+try+" try", 3)
	}
	clubStarts(t, file, clubSteps)
	wantClubSteps(t, file, "step 4 failed, and the next version has a better one. After its start", 5)
}

// Something stops Migrate at each of its statements in turn. Then Migrate runs again.
func TestStoppedAnywhere(t *testing.T) {
	for _, reason := range []string{"the database went away", "one statement failed", "ctx ended"} {
		for n := 1; ; n++ {
			ctx, cancel := context.WithCancel(t.Context())
			line := &clubLine{file: newClubFile(t), at: n}
			switch reason {
			case "the database went away":
				line.gone = true
			case "one statement failed":
				line.fail = errors.New("disk I/O error")
			default:
				line.call = func(string) { cancel() }
			}
			db := openClub(t, line)
			err := Migrate(ctx, db, clubSteps)
			cancel()
			if line.seen < n {
				break // Migrate sends fewer statements than that
			}
			when := fmt.Sprintf("%s just before statement %d of Migrate, and Migrate returned %q. After that", reason, n, fmt.Sprint(err))
			clubIsIdle(t, db)
			if line.gone {
				db.Close()
				db = openClub(t, &clubLine{file: line.file})
			}
			line.at = 0
			got := readClub(t, db)
			whole := 0
			for whole <= 5 && got != clubAfter(t, whole) {
				whole++
			}
			if whole > 5 {
				t.Fatalf("%s, the database has\n%swhich is not what whole steps make of it", when, got)
			}
			if err == nil && whole < 5 {
				t.Fatalf("%s, only %d of 5 steps were done, want the error or all steps", when, whole)
			}
			err = Migrate(t.Context(), db, clubSteps)
			noOwnLock(t, err)
			if err != nil {
				t.Fatalf("%s, %d of 5 steps were done, and the next Migrate returned %v, want it to go on from there", when, whole, err)
			}
			db.Close()
			wantClubSteps(t, line.file, when+" and after the next Migrate", 5)
		}
	}
}

// A second program dies between two statements of a step.
func TestProgramDies(t *testing.T) {
	for number := 1; number <= 5; number++ {
		file := newClubFile(t)
		out, code := runClubProgram(t, file, "CLUB_DIES_IN="+strconv.Itoa(number))
		if code != 3 {
			t.Fatalf("the program should have died in step %d, and it ended with code %d: %s", number, code, out)
		}
		when := fmt.Sprintf("a program died in the middle of step %d. After that", number)
		wantClubSteps(t, file, when, number-1)
		db := openClub(t, &clubLine{file: file})
		err := Migrate(t.Context(), db, clubSteps)
		db.Close()
		if err != nil {
			t.Fatalf("%s, Migrate returned %v, want it to go on from there", when, err)
		}
		wantClubSteps(t, file, when+" and after the next start", 5)
	}
}

// clubIsIdle waits for a rollback that database/sql does in a goroutine of its own.
func clubIsIdle(t *testing.T, db *sql.DB) {
	t.Helper()
	for start := time.Now(); db.Stats().InUse != 0; time.Sleep(time.Millisecond) {
		if time.Since(start) > 10*time.Second {
			t.Fatalf("Migrate returned an error, and %d connection is still in use, maybe with an open transaction", db.Stats().InUse)
		}
	}
}

// TestMain lets the tests start this program a second time, as the program of a club.
func TestMain(m *testing.M) {
	dies, _ := strconv.Atoi(os.Getenv("CLUB_DIES_IN"))
	sqlite.MustRegisterScalarFunction("power_cut", 0, func(*sqlite.FunctionContext, []driver.Value) (driver.Value, error) {
		os.Exit(3)
		return nil, nil
	})
	file := os.Getenv("CLUB_FILE")
	if file == "" {
		os.Exit(m.Run())
	}
	steps := slices.Clone(clubSteps)
	if n, _ := strconv.Atoi(os.Getenv("CLUB_STEPS")); n > 0 {
		steps = steps[:n]
	}
	if dies > 0 {
		steps[dies-1].SQL = strings.TrimRight(steps[dies-1].SQL, "; \n\t") + "; SELECT power_cut();"
	}
	os.Exit(clubProgram(file, steps))
}

// runClubProgram runs the program of a club to its end, on file.
func runClubProgram(t *testing.T, file string, env ...string) (out string, code int) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, self)
	// Without the last setting, a program built with -race waits for a second at its end.
	cmd.Env = append(append(os.Environ(), "CLUB_FILE="+file, "GORACE="+os.Getenv("GORACE")+" atexit_sleep_ms=0"), env...)
	text, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatalf("cannot start a second program: %v", err)
	}
	return strings.TrimSpace(string(text)), cmd.ProcessState.ExitCode()
}

// clubProgram starts as the program of a club does, and returns the code it ends with.
func clubProgram(file string, steps []Step) int {
	db := sql.OpenDB(&clubLine{file: file})
	defer db.Close()
	if err := Migrate(context.Background(), db, steps); err != nil {
		fmt.Println("Migrate:", err)
		return 4
	}
	if len(steps) < len(clubSteps) {
		return 0
	}
	var cents int
	if err := db.QueryRow("SELECT cents FROM plots WHERE no = 2").Scan(&cents); err != nil || cents != 6750 {
		fmt.Printf("Migrate returned nil, and plot 2 costs %d cents (%v), want 6750\n", cents, err)
		return 5
	}
	return 0
}
