// Package trip_test runs the program whose folder is in WHERE and looks at what it prints.
// It does not read the code. BRIEF.md says what the program has to do.
package trip_test

import (
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/ownprogram"
)

// program is the learner's program, built once for all tests.
var program string

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "trip")
	if err == nil {
		program, err = build(tmp)
	}
	code := 1
	if err != nil {
		fmt.Println(err)
	} else {
		code = m.Run()
	}
	os.RemoveAll(tmp)
	os.Exit(code)
}

func build(tmp string) (string, error) {
	dir, err := ownprogram.Folder("BRIEF.md says what to build")
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		return "", fmt.Errorf("there is no go.mod in %s. Run go mod init example.com/trip there", dir)
	}
	run := func(args ...string) (string, error) {
		cmd := exec.Command("go", args...)
		cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOWORK=off")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("go %s in %s: %w\n%s", args[0], dir, err, out)
		}
		return string(out), nil
	}
	out, err := run("list", "-f", `{{if eq .Name "main"}}main {{.ImportPath}}{{end}}`, "./...")
	if err != nil {
		return "", err
	}
	var mains []string
	for line := range strings.Lines(out) {
		if path, ok := strings.CutPrefix(strings.TrimSpace(line), "main "); ok {
			mains = append(mains, path)
		}
	}
	if len(mains) != 1 {
		return "", fmt.Errorf("the module in %s has %d main packages, want 1: %q", dir, len(mains), mains)
	}
	bin := filepath.Join(tmp, "trip.exe") // Windows needs the ending, the others allow it
	_, err = run("build", "-o", bin, mains[0])
	return bin, err
}

// journey is a folder in which the program is started.
type journey struct {
	t   *testing.T
	dir string
}

func start(t *testing.T, friends ...string) journey {
	j := journey{t, t.TempDir()}
	for _, f := range friends {
		j.do("friend", f)
	}
	return j
}

// run starts the program. ownprogram stops it after 10 seconds.
func (j journey) run(args ...string) (stdout, stderr string, code int) {
	j.t.Helper()
	return ownprogram.Run(j.t, "trip "+show(args), j.dir, program, args...)
}

// do runs a command that has to work and returns the lines it prints.
func (j journey) do(args ...string) []string {
	j.t.Helper()
	out, errs, code := j.run(args...)
	if code != 0 {
		j.t.Fatalf("trip %s: exit code %d, want 0\nstdout: %s\nstderr: %s", show(args), code, out, errs)
	}
	var lines []string
	for line := range strings.Lines(out) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// refuses runs a command that must not work.
func (j journey) refuses(why string, args ...string) {
	j.t.Helper()
	j.refusesNaming(nil, why, args...)
}

// refusesNaming is refuses for a reason that has to hold one of the names.
func (j journey) refusesNaming(names []string, why string, args ...string) {
	j.t.Helper()
	out, errs, code := j.run(args...)
	if strings.Contains(errs, "goroutine 1 [") {
		j.t.Errorf("trip %s, with %s: want a reason that a person can read, and this is a stack trace:\n%s", show(args), why, errs)
		return
	}
	if names != nil && !slices.ContainsFunc(names, func(n string) bool { return strings.Contains(errs, n) }) {
		j.t.Errorf("trip %s, with %s: stderr %q, want a reason with %s in it", show(args), why, errs, strings.Join(names, " or "))
	}
	if code == 0 || strings.TrimSpace(out) != "" || strings.TrimSpace(errs) == "" {
		j.t.Errorf("trip %s, with %s: exit code %d, stdout %q, stderr %q\nwant a code other than 0, an empty stdout and the reason in stderr", show(args), why, code, out, errs)
	}
}

func show(args []string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = a
		if a == "" || strings.ContainsAny(a, " \"") {
			quoted[i] = strconv.Quote(a)
		}
	}
	return strings.Join(quoted, " ")
}

// holds checks that list has one line per expense, and that each has all parts of its own.
func (j journey) holds(want ...[]string) {
	j.t.Helper()
	got := j.do("list")
	ok := len(got) == len(want)
	for i := 0; ok && i < len(want); i++ {
		for _, part := range want[i] {
			ok = ok && holdsPart(got[i], part)
		}
	}
	if !ok {
		j.t.Errorf("list printed\n  %s\nwant one line for each of these, in this order, with all its parts:\n  %q", strings.Join(got, "\n  "), want)
	}
}

var amount = regexp.MustCompile(`^\d+\.\d\d$`)

// holdsPart looks for part in line. An amount has to stand alone there: 15.00 does not hold 5.00.
func holdsPart(line, part string) bool {
	if !amount.MatchString(part) {
		return strings.Contains(line, part)
	}
	return regexp.MustCompile(`(^|[^\d.,])` + regexp.QuoteMeta(part) + `($|\D)`).MatchString(line)
}

func TestList(t *testing.T) {
	j := start(t, "Ana", "Ben", "Zoë")
	j.holds()
	j.do("paid", "Zoë", "7", "stamps")
	j.do("paid", "Ana", "90", "boat")
	j.do("paid", "Ben", "12.5", "bread and cheese")
	j.do("paid", "Ana", "0.05", `a "bag", 100% paper`)
	j.do("paid", "Ana", "90.00", "boat")
	j.do("paid", "Zoë", "1", "salt;  oil, 5 | 7\tpepper")
	j.do("paid", "Ben", "10000", "the hut")
	all := [][]string{
		{"Zoë", "7.00", "stamps"},
		{"Ana", "90.00", "boat"},
		{"Ben", "12.50", "bread and cheese"},
		{"Ana", "0.05", `a "bag", 100% paper`},
		{"Ana", "90.00", "boat"},
		{"Zoë", "1.00", "salt;  oil, 5 | 7", "pepper"}, // a table may show the tab in its own way
		{"Ben", "10000.00", "the hut"},
	}
	j.holds(all...)

	j.do("undo")
	j.do("undo")
	j.do("undo")
	j.holds(all[:4]...)
	j.do("paid", "Zoë", "3", "tea")
	j.holds(append(all[:4:4], []string{"Zoë", "3.00", "tea"})...)
}

func TestUndoLeavesTheFriends(t *testing.T) {
	j := start(t, "Ana", "Ben")
	j.do("paid", "Ana", "4", "tea")
	j.do("friend", "Zoë")
	j.do("undo")
	j.holds()
	j.refuses("no expense any more", "undo")
	j.do("paid", "Zoë", "6", "cake")
	j.settled([]string{"Ana", "Ben", "Zoë"}, []expense{{"Zoë", 600}})
}

func TestAnotherFolderIsAnotherJourney(t *testing.T) {
	first, second := start(t, "Ana"), start(t, "Ben")
	first.do("paid", "Ana", "5", "map")
	second.holds()
	second.refusesNaming([]string{"Ana"}, "a payer who is only on the other journey", "paid", "Ana", "5", "map")
	first.holds([]string{"Ana", "5.00", "map"})
}

var payment = regexp.MustCompile(`^(\S+) pays (\S+) (\d+)\.(\d\d)$`)

type expense struct {
	who   string
	cents int
}

// settled runs settle and checks that everybody has spent the same afterwards. There are
// many right ways to do that.
func (j journey) settled(friends []string, expenses []expense) {
	j.t.Helper()
	spent, total := map[string]int{}, 0
	for _, f := range friends {
		spent[f] = 0
	}
	for _, e := range expenses {
		spent[e.who] += e.cents
		total += e.cents
	}
	lines := j.do("settle")
	text := strings.Join(lines, "\n  ")
	if len(lines) == 0 {
		j.t.Errorf("settle printed nothing, want payments or All even")
		return
	}
	if len(lines) != 1 || lines[0] != "All even" {
		for _, line := range lines {
			m := payment.FindStringSubmatch(line)
			if m == nil {
				j.t.Errorf("settle printed the line %q, want one such as \"Ben pays Ana 21.66\"", line)
				return
			}
			cents, _ := strconv.Atoi(m[3] + m[4])
			_, from := spent[m[1]]
			_, to := spent[m[2]]
			if !from || !to || m[1] == m[2] || cents == 0 {
				j.t.Errorf("settle printed %q, want two different friends and more than 0.00. The friends are %q", line, friends)
				return
			}
			spent[m[1]] += cents
			spent[m[2]] -= cents
		}
		if len(lines) > len(friends)-1 {
			j.t.Errorf("settle printed %d payments for %d friends, want at most %d:\n  %s", len(lines), len(friends), len(friends)-1, text)
		}
	}
	for _, f := range friends {
		// Multiplied by the number of friends, an equal share is a whole number.
		if off := spent[f]*len(friends) - total; off <= -len(friends) || off >= len(friends) {
			j.t.Errorf("the expenses are %s, shared by %d. settle printed\n  %s\nand then %s has spent %.2f, want less than a cent away from %.4f",
				describe(expenses), len(friends), text, f, float64(spent[f])/100, float64(total)/100/float64(len(friends)))
		}
	}
}

func describe(expenses []expense) string {
	var parts []string
	for _, e := range expenses {
		parts = append(parts, fmt.Sprintf("%s %d.%02d", e.who, e.cents/100, e.cents%100))
	}
	return strings.Join(parts, ", ")
}

func TestSettle(t *testing.T) {
	five := []string{"Ana", "Ben", "Zoë", "Dan", "Eva"}
	tests := []struct {
		name     string
		friends  []string
		expenses []expense
	}{
		{"as in the brief", five[:3], []expense{{"Ana", 9000}, {"Ben", 1250}}},
		{"three share ten", five[:3], []expense{{"Ana", 1000}}},
		{"two paid the same", five[:3], []expense{{"Ana", 1000}, {"Ben", 1000}}},
		{"one cent", five[:2], []expense{{"Ana", 1}}},
		{"a chain", five, []expense{{"Ana", 5000}, {"Ben", 4000}, {"Zoë", 3000}, {"Dan", 2000}, {"Eva", 1000}}},
		{"one friend", five[:1], []expense{{"Ana", 700}}},
		{"small amounts", five[:3], []expense{{"Ana", 10}, {"Ana", 20}, {"Ana", 110}, {"Ben", 201}}},
		{"seven friends", append(five[:5:5], "Finn", "Gil"), []expense{{"Ana", 1000}}},
		{"large amounts", five, []expense{{"Ana", 1000000}, {"Ana", 999999}, {"Eva", 3}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := start(t, tt.friends...)
			for _, e := range tt.expenses {
				j.do("paid", e.who, fmt.Sprintf("%d.%02d", e.cents/100, e.cents%100), "something")
			}
			j.settled(tt.friends, tt.expenses)
		})
	}
}

// The numbers are the same in every run, so a failure comes back.
func TestSettleManyJourneys(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 12 {
		friends := []string{"Ana", "Ben", "Zoë", "Dan", "Eva", "Finn"}[:2+r.IntN(5)]
		j := start(t, friends...)
		var expenses []expense
		for range 1 + r.IntN(8) {
			e := expense{friends[r.IntN(len(friends))], 1 + r.IntN(20000)}
			expenses = append(expenses, e)
			j.do("paid", e.who, fmt.Sprintf("%d.%02d", e.cents/100, e.cents%100), "something")
		}
		if j.settled(friends, expenses); t.Failed() {
			return
		}
	}
}

func TestAllEven(t *testing.T) {
	j := start(t)
	even := func(when string) {
		t.Helper()
		if got := j.do("settle"); len(got) != 1 || got[0] != "All even" {
			t.Errorf("settle %s printed %q, want All even", when, got)
		}
	}
	even("on an empty list")
	j.do("friend", "Ana")
	j.do("friend", "Ben")
	even("without expenses")
	j.do("paid", "Ana", "4", "tea")
	j.do("paid", "Ben", "4", "cake")
	even("after two equal expenses")
	j.do("friend", "Zoë")
	j.settled([]string{"Ana", "Ben", "Zoë"}, []expense{{"Ana", 400}, {"Ben", 400}})
}

func TestRefuses(t *testing.T) {
	j := start(t, "Ana", "Ben")
	j.refuses("no expense yet", "undo")
	j.do("paid", "Ana", "8", "tea")

	j.refuses("no command")
	j.refuses("a command that does not exist", "pay", "Ana", "8", "tea")
	j.refuses("too few arguments", "friend")
	j.refuses("too many arguments", "friend", "Zoë", "Dan")
	j.refuses("too few arguments", "paid", "Ana", "8")
	j.refuses("too many arguments", "paid", "Ana", "8", "green", "tea")
	j.refuses("too many arguments", "list", "all")
	j.refuses("too many arguments", "settle", "now")
	j.refuses("too many arguments", "undo", "2")
	j.refusesNaming([]string{"Ana"}, "a friend who is on the list already", "friend", "Ana")
	j.refuses("an empty name", "friend", "")
	j.refusesNaming([]string{"Ana Maria"}, "a name with a space", "friend", "Ana Maria")
	j.refuses("a name with a tab", "friend", "Ana\tMaria")
	j.refuses("a name with a line break", "friend", "Ana\nMaria")
	j.refuses("nothing that it was for", "paid", "Ana", "8", "")
	j.refuses("a line break in what it was for", "paid", "Ana", "8", "tea\ncake")
	j.refusesNaming([]string{"Zoë"}, "a payer who is not on the list", "paid", "Zoë", "8", "tea")
	for _, amount := range []string{"", "-3", "+3", " 3", "0", "0.00", ".5", "5.", "1.234", "1e3", "12,50", "ten", "NaN", "5 EUR", "0x10", "10000.01", "99999999999999999999"} {
		j.refusesNaming([]string{amount}, "the amount "+strconv.Quote(amount), "paid", "Ana", amount, "tea")
	}

	// Nothing of that has changed the list.
	j.holds([]string{"Ana", "8.00", "tea"})
	j.settled([]string{"Ana", "Ben"}, []expense{{"Ana", 800}})
}

func TestCannotSave(t *testing.T) {
	j := start(t, "Ana", "Ben")
	j.do("paid", "Ana", "8", "tea")
	empty := start(t)
	for _, dir := range []string{j.dir, empty.dir} {
		mode(t, dir, 0o555, 0o444)
		t.Cleanup(func() { mode(t, dir, 0o755, 0o644) }) // or the folder cannot be removed
	}
	if os.WriteFile(filepath.Join(empty.dir, "probe"), nil, 0o644) == nil {
		t.Skip("on Windows, and for the user root, a folder cannot be closed in this way")
	}
	empty.refuses("a folder in which nobody may write", "friend", "Ana")
	for _, args := range [][]string{{"friend", "Zoë"}, {"paid", "Ben", "3", "cake"}, {"undo"}} {
		j.refuses("a folder in which nobody may write", args...)
	}
	for range 2 { // while the folder is closed, and once it is open again
		j.holds([]string{"Ana", "8.00", "tea"})
		j.settled([]string{"Ana", "Ben"}, []expense{{"Ana", 800}})
		mode(t, j.dir, 0o755, 0o644)
	}
}

// A full disk stops a program in the middle of a file. Here a limit of the shell does that.
func TestDiskFull(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no such limit")
	}
	j := start(t, "Ana", "Ben")
	long := strings.Repeat("a long story ", 200)
	j.do("paid", "Ana", "8", long)
	limited := []string{"-c", `ulimit -f 1 && exec "$0" "$@"`, program, "paid", "Ben", "3", long}
	if out, errs, code := ownprogram.Run(t, "trip paid, with a full disk", j.dir, "sh", limited...); code == 0 {
		t.Errorf("the disk was full, and trip paid ended with code 0, want another one\nstdout: %s\nstderr: %s", out, errs)
	}
	if out, errs, code := j.run("list"); code != 0 || !strings.Contains(out, "8.00") || strings.Contains(out, "3.00") {
		t.Errorf("the disk was full while trip paid saved, and now the list is not as it was before.\nlist: exit code %d, stdout %.200q, stderr %.200q\nwant the one expense of 8.00", code, out, errs)
	}
}

// mode sets who may write in dir and all that is in it.
func mode(t *testing.T, dir string, folders, files fs.FileMode) {
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.Chmod(path, folders)
		}
		return os.Chmod(path, files)
	})
	if err != nil {
		t.Error(err)
	}
}

func TestDamagedFiles(t *testing.T) {
	const letter = "\x00\x01 This is a letter to my aunt, and not a list of expenses.\n"
	for _, tt := range []struct {
		name  string
		write func(old []byte) []byte
	}{
		{"another text in its files", func([]byte) []byte { return []byte(letter) }},
		{"another text after its own", func(old []byte) []byte { return append(old, letter...) }},
		{"the JSON of another program in its files", func([]byte) []byte { return []byte(`{"letter": "to my aunt"}` + "\n") }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j := start(t, "Ana", "Ben")
			j.do("paid", "Ana", "8", "tea")
			damaged, names := map[string]string{}, []string{}
			eachFile(t, j.dir, func(path string) {
				old, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				text := tt.write(old)
				if err := os.WriteFile(path, text, 0o644); err != nil {
					t.Fatal(err)
				}
				damaged[path] = string(text)
				names = append(names, filepath.Base(path))
			})
			if len(names) == 0 {
				t.Fatal("after friend and paid there is no file in the folder where the program was started")
			}
			for _, args := range [][]string{{"list"}, {"settle"}, {"friend", "Zoë"}, {"paid", "Ana", "3", "cake"}, {"undo"}} {
				j.refusesNaming(names, tt.name, args...)
			}
			for path, text := range damaged {
				if data, err := os.ReadFile(path); err != nil || string(data) != text {
					t.Errorf("%s held something that the program did not write, and the program changed it", filepath.Base(path))
				}
			}
		})
	}
}

func eachFile(t *testing.T, dir string, use func(path string)) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			use(path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
