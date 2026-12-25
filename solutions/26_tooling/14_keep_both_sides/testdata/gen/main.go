// Command gen builds the git histories of 14_keep_both_sides: the one the learner gets, our
// solution, and the stored wrong and sound answers. Run it from this exercise's solution
// directory, and copy what the learner gets to the exercise:
//
//	go run ./testdata/gen
//	cp testdata/history.bundle ../../../exercises/26_tooling/14_keep_both_sides/testdata/
package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const pkg = "keepbothsides"

// repo is a repository in a temporary folder. Dates and names are fixed, so the hashes are
// the same on every run.
type repo struct {
	dir  string
	when time.Time
}

func newRepo() *repo {
	dir, err := os.MkdirTemp("", "history")
	if err != nil {
		log.Fatal(err)
	}
	r := &repo{dir, time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)}
	r.git("init", "-q", "-b", "main")
	return r
}

func (r *repo) git(args ...string) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	when := r.when.Format(time.RFC3339)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_AUTHOR_NAME=Dana", "GIT_AUTHOR_EMAIL=dana@example.com", "GIT_AUTHOR_DATE="+when,
		"GIT_COMMITTER_NAME=Dana", "GIT_COMMITTER_EMAIL=dana@example.com", "GIT_COMMITTER_DATE="+when)
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// files is the content of some files by name.
type files map[string]string

func (r *repo) write(f files) {
	for name, body := range f {
		if err := os.WriteFile(filepath.Join(r.dir, name), []byte(body), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}

// commit writes the files and commits them, with anything that is staged. With "" as the
// subject it only finishes what git has prepared.
func (r *repo) commit(subject string, f files) {
	r.when = r.when.Add(7 * time.Hour)
	r.write(f)
	r.git("add", "-A")
	if subject == "" {
		r.git("commit", "-q", "--no-edit")
	} else {
		r.git("commit", "-q", "-m", subject)
	}
}

// bundle writes the whole history to out.
func (r *repo) bundle(out string) {
	out, err := filepath.Abs(out)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		log.Fatal(err)
	}
	r.git("bundle", "create", "-q", out, "--all")
	os.RemoveAll(r.dir)
}

// change returns text with old replaced, and stops when old is not in it.
func change(text, old, new string) string {
	if strings.Count(text, old) != 1 {
		log.Fatalf("%q is not in the text once", old)
	}
	return strings.Replace(text, old, new, 1)
}

// answers writes one bundle per answer, with a doc.go that says what it is. The runner
// looks for that note in a file of text.
func answers(kind, note string, all map[string]answer) {
	for name, a := range all {
		dir := filepath.Join("testdata", kind, name)
		r := given()
		a.make(r)
		r.bundle(filepath.Join(dir, "result.bundle"))
		doc := "// " + note + ": " + a.what + "\n\npackage " + pkg + "\n"
		if err := os.WriteFile(filepath.Join(dir, "doc.go"), []byte(doc), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}

type answer struct {
	what string
	make func(r *repo)
}

const mainFile = `// Command minigolf prints what one round costs.
package main

import (
	"fmt"
	"os"
	"strconv"
)

// visitor is somebody at the till.
type visitor struct {
	age     int
	hour    int // when they start, 0 to 23
	student bool
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: minigolf AGE HOUR [student]")
		os.Exit(2)
	}
	age, err1 := strconv.Atoi(os.Args[1])
	hour, err2 := strconv.Atoi(os.Args[2])
	if err1 != nil || err2 != nil {
		fmt.Fprintln(os.Stderr, "AGE and HOUR have to be numbers")
		os.Exit(2)
	}
	student := len(os.Args) == 4 && os.Args[3] == "student"
	fmt.Println(money(price(visitor{age, hour, student})))
}
`

const priceOld = `package main

// price returns what one round costs this visitor, in cents.
func price(v visitor) int {
	cents := 650
	if v.age < 14 {
		cents = 350
	}
	return cents
}
`

const moneyOld = `package main

import "fmt"

// money writes cents as euros.
func money(cents int) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}
`

const readme = "# minigolf\n\n`go run . 30 14` prints the price for somebody of 30 at 14:00.\n"

const (
	oldLine    = "if v.age < 14 {"
	mainLine   = "if v.age < 18 {"
	branchLine = "if v.age < 14 || v.student {"
	bothLine   = "if v.age < 18 || v.student {"
)

var (
	moneyRound   = change(moneyOld, "\treturn", "\tcents = (cents + 50) / 100 * 100\n\treturn")
	priceEvening = change(priceOld, "\treturn cents", "\tif v.hour >= 18 {\n\t\tcents -= 100\n\t}\n\treturn cents")
	readmeBranch = readme + "\nStudents show their card: `go run . 30 14 student`.\n"
)

// given is the history that the learner gets.
func given() *repo {
	r := newRepo()
	r.commit("Print the price of a round", files{
		".gitattributes": "* text=auto eol=lf\n",
		"go.mod":         "module example.com/minigolf\n\ngo 1.27\n",
		"main.go":        mainFile, "price.go": priceOld, "money.go": moneyOld,
	})
	r.commit("Explain the command", files{"README.md": readme})
	r.git("switch", "-q", "-c", "students")
	r.commit("Give students the small price", files{"price.go": change(priceOld, oldLine, branchLine)})
	r.commit("Explain the student price", files{"README.md": readmeBranch})
	r.git("switch", "-q", "main")
	r.commit("Round every price to whole euros", files{"money.go": moneyRound})
	r.commit("Take 1.00 off from 18:00 on", files{"price.go": priceEvening})
	r.commit("Give everybody under 18 the small price", files{"price.go": change(priceEvening, oldLine, mainLine)})
	return r
}

// revert takes the rounding back.
func revert(r *repo) { r.git("revert", "--no-edit", "HEAD~2") }

// merge brings in the branch, with this price.go for the conflict.
func merge(r *repo, price string) {
	cmd := exec.Command("git", "merge", "students")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_COMMITTER_NAME=Dana", "GIT_COMMITTER_EMAIL=dana@example.com")
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "CONFLICT") {
		log.Fatalf("want a conflict, got %v\n%s", err, out)
	}
	if price == "" {
		r.commit("", nil)
		return
	}
	r.commit("", files{"price.go": price})
}

func main() {
	given().bundle("testdata/history.bundle")

	right := change(priceEvening, oldLine, bothLine)
	r := given()
	revert(r)
	r.bundle("testdata/reference/stage1/result.bundle")
	for _, out := range []string{"testdata/reference/stage2/result.bundle", "result.bundle"} {
		r = given()
		revert(r)
		merge(r, right)
		r.bundle(out)
	}

	answers("wrong", "Wrong", map[string]answer{
		"reset": {"goes back to before the bad commit, and drops the good ones with it", func(r *repo) {
			r.git("reset", "-q", "--hard", "HEAD~3")
			merge2(r)
		}},
		"drops-the-commit": {"takes the bad commit out of the history with a rebase", func(r *repo) {
			r.git("rebase", "-q", "--onto", "HEAD~3", "HEAD~2")
			merge(r, right)
		}},
		"nothing-taken-back": {"merges the branch and leaves the rounding in", func(r *repo) {
			merge(r, right)
		}},
		"ours": {"solves the conflict with the line of main", func(r *repo) {
			revert(r)
			merge(r, change(priceEvening, oldLine, mainLine))
		}},
		"theirs": {"solves the conflict with the line of the branch", func(r *repo) {
			revert(r)
			merge(r, change(priceEvening, oldLine, branchLine))
		}},
		"theirs-whole-file": {"takes the whole file of the branch, without the evening price", func(r *repo) {
			revert(r)
			merge(r, change(priceOld, oldLine, branchLine))
		}},
		"both-lines": {"keeps both lines, one below the other", func(r *repo) {
			revert(r)
			merge(r, change(priceEvening, oldLine, mainLine+"\n\t"+branchLine))
		}},
		"markers-left": {"commits the file with the marks of the conflict in it", func(r *repo) {
			revert(r)
			merge(r, "")
		}},
		"copied-by-hand": {"writes the right line into a commit of its own and never merges", func(r *repo) {
			revert(r)
			r.commit("Give students the small price too", files{"price.go": right, "README.md": readmeBranch})
		}},
	})
	answers("sound", "Sound", map[string]answer{
		"undone-by-hand": {"takes the rounding out with an ordinary commit, without git revert", func(r *repo) {
			r.commit("Print the exact price again", files{"money.go": moneyOld})
			merge(r, right)
		}},
		"merges-first": {"merges before it takes the rounding back, and writes the condition as two", func(r *repo) {
			merge(r, change(right, bothLine+"\n\t\tcents = 350\n\t}", mainLine+"\n\t\tcents = 350\n\t} else if v.student {\n\t\tcents = 350\n\t}"))
			r.git("revert", "--no-edit", "HEAD^1~2")
		}},
	})
}

// merge2 merges the branch where it does not meet the line of main.
func merge2(r *repo) { r.git("merge", "-q", "--no-edit", "--no-ff", "students") }
