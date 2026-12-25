// Command gen builds the git histories of 13_split_the_change: the one the learner gets, our
// solution, and the stored wrong and sound answers. Run it from this exercise's solution
// directory, and copy what the learner gets to the exercise:
//
//	go run ./testdata/gen
//	cp testdata/{history.bundle,change.diff} ../../../exercises/26_tooling/13_split_the_change/testdata/
package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const pkg = "splitthechange"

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

const mainOld = `// Command dishes says who washes up. The rota began on day 1.
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: dishes DAY")
		os.Exit(2)
	}
	fmt.Println(turn(number(os.Args[1])))
}

// number reads a day, and ends the program if text is not one.
func number(text string) int {
	day, err := strconv.Atoi(text)
	if err != nil || day < 1 {
		fmt.Fprintf(os.Stderr, "%q is not a day: use 1, 2, 3 and so on\n", text)
		os.Exit(2)
	}
	return day
}
`

const rotaOld = `package main

// turn returns who washes up on this day. The first name has day 1.
func turn(day int) string {
	return names[day%len(names)]
}

// names holds everybody in the flat, in the order of their turns.
var names = []string{
	"Ana",
	"Ben",
	"Caro",
}
`

const weekFunc = `
// week returns who washes up on this day and on the six after it.
func week(first int) []string {
	var list []string
	for day := first; day < first+7; day++ {
		list = append(list, turn(day))
	}
	return list
}
`

var (
	rotaFour  = change(rotaOld, "\t\"Caro\",\n", "\t\"Caro\",\n\t\"Emre\",\n")
	rotaFixed = change(rotaFour, "names[day%", "names[(day-1)%")
	mainWeek  = change(change(mainOld, "\tif len(os.Args) != 2", `	if len(os.Args) == 3 && os.Args[1] == "-week" {
		for _, name := range week(number(os.Args[2])) {
			fmt.Println(name)
		}
		return
	}
	if len(os.Args) != 2`), "usage: dishes DAY", "usage: dishes [-week] DAY")
	mainDebug = change(mainWeek, "func main() {\n", "func main() {\n\tfmt.Println(\"DEBUG\", os.Args)\n")
)

// given is the history that the learner gets.
func given() *repo {
	r := newRepo()
	r.commit("Print whose turn it is", files{
		".gitattributes": "* text=auto eol=lf\n",
		"go.mod":         "module example.com/dishes\n\ngo 1.27\n",
		"main.go":        mainOld,
		"rota.go":        rotaOld,
	})
	r.commit("Add Emre to the rota", files{"rota.go": rotaFour})
	r.commit("Explain the command", files{"README.md": "# dishes\n\n`go run . 5` prints who washes up on day 5.\n"})
	return r
}

func main() {
	given().bundle("testdata/history.bundle")

	r := given()
	r.write(files{"main.go": mainDebug, "rota.go": rotaFixed + weekFunc})
	cmd := exec.Command("git", "-c", "core.abbrev=7", "diff")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	diff, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("testdata/change.diff", diff, 0o644); err != nil {
		log.Fatal(err)
	}
	os.RemoveAll(r.dir)

	const fix, option = "Let the rota begin with the first name", "Print a whole week with -week"
	fixed, both := files{"rota.go": rotaFixed}, files{"main.go": mainWeek, "rota.go": rotaFixed + weekFunc}
	r = given()
	r.commit(fix, fixed)
	r.commit(option, both)
	r.bundle("result.bundle")

	answers("wrong", "Wrong", map[string]answer{
		"one-commit": {"puts the whole change into one commit", func(r *repo) {
			r.commit("Repair the rota and add -week", both)
		}},
		"one-commit-per-file": {"splits by file, so a part of -week comes with the repair", func(r *repo) {
			r.commit(fix, files{"rota.go": rotaFixed + weekFunc})
			r.commit(option, files{"main.go": mainWeek})
		}},
		"option-first": {"commits -week before the repair, so nobody can have the repair alone", func(r *repo) {
			r.commit(option, files{"main.go": mainWeek, "rota.go": rotaFour + weekFunc})
			r.commit(fix, both)
		}},
		"half-an-option": {"commits main.go before the function that it calls", func(r *repo) {
			r.commit(fix, fixed)
			r.commit(option, files{"main.go": mainWeek})
			r.commit("Add week", both)
		}},
		"keeps-debug": {"commits the DEBUG line with the option", func(r *repo) {
			r.commit(fix, fixed)
			r.commit(option, files{"main.go": mainDebug, "rota.go": rotaFixed + weekFunc})
		}},
		"debug-removed-later": {"commits the DEBUG line and removes it with one more commit", func(r *repo) {
			r.commit(fix, fixed)
			r.commit(option, files{"main.go": mainDebug, "rota.go": rotaFixed + weekFunc})
			r.commit("Remove the DEBUG line", both)
		}},
		"same-message": {"gives both commits the same first line", func(r *repo) {
			r.commit("Change the rota", fixed)
			r.commit("Change the rota", both)
		}},
		"rewrites-old": {"puts the repair into the last old commit with --amend", func(r *repo) {
			r.write(fixed)
			r.git("add", "-A")
			r.git("commit", "-q", "--amend", "--no-edit")
			r.commit(option, both)
		}},
		"only-the-repair": {"commits the repair and never the option", func(r *repo) {
			r.commit(fix, fixed)
		}},
		"nothing-committed": {"hands in the clone without a commit", func(r *repo) {}},
	})
	answers("sound", "Sound", map[string]answer{
		"three-commits": {"adds the function and the option in two commits, and each one builds", func(r *repo) {
			r.commit(fix, fixed)
			r.commit("Add week", files{"rota.go": rotaFixed + weekFunc})
			r.commit(option, files{"main.go": mainWeek})
		}},
		"two-branches": {"has the repair and the option on a branch each, and merges them", func(r *repo) {
			r.git("switch", "-q", "-c", "week")
			r.commit(option, files{"main.go": mainWeek, "rota.go": rotaFour + weekFunc})
			r.git("switch", "-q", "main")
			r.commit(fix, fixed)
			r.git("merge", "-q", "--no-edit", "week")
		}},
	})
}
