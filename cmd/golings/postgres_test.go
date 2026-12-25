package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Every program here is a stand-in of the test: no real server is started, asked
// or stopped.
const (
	fakePsql = `#!/bin/sh
here=$(dirname "$0")
input=$(cat)
test -e "$here/refuse" && exit 2
case "$input" in
*data_directory*) cat "$here/folder" ;;
*pg_stat_file*) # sees the files of the folder it runs on
  name=${input#*\'}; test -e "$(cat "$here/runs-on")/${name%%\'*}" && echo t || echo f ;;
*pg_backend_pid*) echo x >> "$here/asked"; cat "$here/parent" ;;
esac
`
	fakePgCtl = `#!/bin/sh
here=$(dirname "$0")
echo "$@" >> "$here/log"
for last; do :; done
if test "$last" = stop; then rm "$2/postmaster.pid"; fi
if test "$last" = start; then sh "$here/start" "$@"; fi
`
	fakeInitdb = `#!/bin/sh
mkdir -p "$2" && echo 17 > "$2/PG_VERSION" && echo > "$2/postgresql.conf"
sleep 0.1
`
)

// fakePostgres makes a repo and Postgres programs that only play their part, and
// returns the folder of the programs.
func fakePostgres(t *testing.T, version string) (bin string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-ins are shell scripts")
	}
	extrasRepo(t)
	bin = t.TempDir()
	write(t, bin, map[string]string{
		"psql": fakePsql, "pg_ctl": fakePgCtl, "initdb": fakeInitdb, "start": "",
		"postgres": "#!/bin/sh\necho 'postgres (PostgreSQL) " + version + "'\n",
		// The computer may have these, and they may work.
		"docker": "#!/bin/sh\nexit 1\n", "podman": "#!/bin/sh\nexit 1\n",
		"log": "", "folder": "/nowhere\n", "runs-on": "/nowhere\n", "parent": "0\n",
	})
	for _, f := range []string{"psql", "pg_ctl", "initdb", "postgres", "docker", "podman"} {
		if err := os.Chmod(filepath.Join(bin, f), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	old := pgPlaces
	pgPlaces = []string{bin}
	t.Cleanup(func() { pgPlaces = old })
	t.Setenv("PATH", bin+string(filepath.ListSeparator)+"/usr/bin"+string(filepath.ListSeparator)+"/bin")
	return bin
}

// asBystander is set for a copy of the test program that only has to live.
const asBystander = "GOLINGS_TEST_BYSTANDER"

func TestMain(m *testing.M) {
	if os.Getenv(asBystander) != "" {
		time.Sleep(10 * time.Minute)
		return
	}
	os.Exit(m.Run())
}

// bystander starts a copy of the test program under a name. It has to live to the
// end. A copy of sleep would not do: on some systems it is one program for many
// commands, which does not run under another name.
func bystander(t *testing.T, name string) (process int) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(file, data, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(file)
	cmd.Env = append(os.Environ(), asBystander+"=yes")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() { cmd.Wait(); close(ended) }()
	t.Cleanup(func() {
		select {
		case <-ended:
			t.Errorf("the program %s, which is not ours, was ended", name)
		default:
			cmd.Process.Kill()
			<-ended
		}
	})
	for programOf(t.Context(), cmd.Process.Pid) != name { // until it has its name
		select {
		case <-ended:
			t.Fatalf("the stand-in for %s ended at once", name)
		case <-time.After(10 * time.Millisecond):
		}
	}
	return cmd.Process.Pid
}

func here(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(pgData())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// onDisk writes what a setup and its server leave behind.
func onDisk(t *testing.T, bin string, port, process int, folder string) pgServer {
	t.Helper()
	s := pgServer{Way: "programs", Port: port, User: "golings", Password: "x", Programs: bin}
	if err := s.save(pgFolder()); err != nil {
		t.Fatal(err)
	}
	write(t, pgData(), map[string]string{"PG_VERSION": "17\n"})
	if process != 0 {
		write(t, pgData(), map[string]string{"postmaster.pid": fmt.Sprintf("%d\n%s\n1798135087\n%d\n", process, folder, port)})
	}
	return s
}

func remove(t *testing.T, answers string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	w := newWalk(strings.NewReader(answers), &out)
	err := w.end(postgresPack, removePostgres(t.Context(), w), true)
	return out.String(), err
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// A process number that is reused, on a port where some Postgres answers. Whatever
// the files say, nobody else is stopped.
func TestRemoveStopsNobodyElse(t *testing.T) {
	const damaged, foreign, noPsql, original, moved = "damaged server.json", "a server that refuses the password", "no psql", "the server of the original", "a copy at the old path of a renamed repo"
	for _, tt := range []struct {
		what, program string
		copied        bool // postmaster.pid names the folder of another copy
		deleted       bool
	}{
		{damaged, "postgres", false, false},
		{damaged, "editor", false, true},
		{damaged, "postgres", true, true},
		{foreign, "postgres", false, false},
		{foreign, "editor", false, true},
		{noPsql, "postgres", false, false},
		{original, "postgres", true, true},
		{moved, "postgres", false, false},
		{"a server on our folder with another process", "postgres", false, false},
	} {
		t.Run(fmt.Sprint(tt.what, ", ", tt.program, ", copied ", tt.copied), func(t *testing.T) {
			bin := fakePostgres(t, "17.1")
			folder := here(t)
			number := bystander(t, tt.program)
			if tt.copied {
				folder = t.TempDir()
				write(t, folder, map[string]string{"postmaster.pid": fmt.Sprintln(number)})
			}
			onDisk(t, bin, answering(t, "127.0.0.1:0", "N"), number, folder)
			write(t, bin, map[string]string{"folder": folder + "\n", "runs-on": folder + "\n", "parent": "1\n"})
			switch tt.what {
			case original: // everything in the copied files is true for that server
				write(t, bin, map[string]string{"parent": fmt.Sprintln(number)})
			case moved: // it names our path, and runs on the renamed folder
				write(t, bin, map[string]string{"runs-on": t.TempDir() + "\n", "parent": fmt.Sprintln(number)})
			case damaged:
				write(t, pgFolder(), map[string]string{"server.json": "{"})
			case foreign:
				write(t, bin, map[string]string{"refuse": ""})
			case noPsql:
				os.Remove(filepath.Join(bin, "psql"))
			}
			out, err := remove(t, "yes\n")
			if log := readText(filepath.Join(bin, "log")); log != "" {
				t.Errorf("pg_ctl ran: %s", log)
			}
			if exists(pgFolder()) == tt.deleted {
				t.Errorf("the folder was deleted: %v, want %v\n%s%v", !tt.deleted, tt.deleted, out, err)
			}
			if !tt.deleted && (err == nil || !strings.Contains(err.Error(), "rm "+filepath.ToSlash(pidPath())) || strings.Contains(out, "Do this now?")) {
				t.Errorf("nothing is proven: %v\n%s\nwant no question and a way out", err, out)
			}
			// The way out works.
			if !tt.deleted {
				os.Remove(pidPath())
				if out, err := remove(t, "yes\n"); err != nil || exists(pgFolder()) {
					t.Errorf("after the advice: %v\n%s", err, out)
				}
			}
		})
	}
}

func TestRemoveStopsOurServer(t *testing.T) {
	bin := fakePostgres(t, "17.1")
	number := bystander(t, "postgres")
	onDisk(t, bin, answering(t, "127.0.0.1:0", "N"), number, here(t))
	write(t, bin, map[string]string{"folder": here(t) + "\n", "runs-on": here(t) + "\n", "parent": fmt.Sprintf(" %d\n", number)})
	write(t, filepath.Join(postgresPack.state(), "unfinished-abc"), map[string]string{"password": "x"})
	if out, err := remove(t, "no\n"); err != nil || !strings.Contains(out, "Nothing was removed") || !exists(pgFolder()) || readText(filepath.Join(bin, "log")) != "" {
		t.Fatalf("after no: %v\n%s", err, out)
	}
	out, err := remove(t, "yes\n")
	if err != nil || exists(postgresPack.state()) {
		t.Fatalf("remove: %v\n%s", err, out)
	}
	if log := readText(filepath.Join(bin, "log")); log != "-D "+filepath.ToSlash(pgData())+" -m fast -w stop\n" {
		t.Errorf("pg_ctl %q", log)
	}
}

// The folder of the repo gets another name while the server runs. The server still
// names the old path, and so does postmaster.pid.
func TestRenamedRepo(t *testing.T) {
	for _, cloned := range []bool{false, true} { // another repo may be at the old path by now
		bin := fakePostgres(t, "17.1")
		old := filepath.Join(t.TempDir(), "old")
		if cloned {
			write(t, old, map[string]string{"postmaster.pid": "1\n"})
		}
		number := bystander(t, "postgres")
		s := onDisk(t, bin, answering(t, "127.0.0.1:0", "N"), number, old)
		write(t, bin, map[string]string{"folder": old + "\n", "runs-on": here(t) + "\n", "parent": fmt.Sprintln(number)})
		if err := s.ours(t.Context()); err != nil {
			t.Errorf("our server after the rename: %v", err)
		}
		// Without a proof nothing goes.
		good := readText(filepath.Join(pgFolder(), "server.json"))
		write(t, pgFolder(), map[string]string{"server.json": "{"})
		if out, err := remove(t, "yes\n"); err == nil || !exists(pgFolder()) || strings.Contains(out, "Do this now?") {
			t.Errorf("the folder may be in use: %v\n%s", err, out)
		}
		write(t, pgFolder(), map[string]string{"server.json": good})
		out, err := remove(t, "yes\n")
		if err != nil || exists(pgFolder()) || !strings.HasSuffix(readText(filepath.Join(bin, "log")), " stop\n") {
			t.Errorf("remove after the rename: %v\n%s", err, out)
		}
		if left, _ := filepath.Glob(filepath.Join(pgData(), "golings-*")); len(left) > 0 {
			t.Errorf("left behind: %v", left)
		}
	}
}

// Our server ends while the question is open, and its number goes to somebody else.
func TestRemoveProvesAgainAfterTheAnswer(t *testing.T) {
	bin := fakePostgres(t, "17.1")
	number := bystander(t, "postgres")
	onDisk(t, bin, answering(t, "127.0.0.1:0", "N"), number, here(t))
	write(t, bin, map[string]string{
		"folder": here(t) + "\n", "runs-on": here(t) + "\n", "parent": fmt.Sprintln(number),
		"psql": strings.Replace(fakePsql, `cat "$here/parent"`, `if test $(wc -l < "$here/asked") -gt 1; then echo 1; else cat "$here/parent"; fi`, 1),
	})
	out, err := remove(t, "yes\n")
	if err == nil || !strings.Contains(out, "Do this now?") {
		t.Errorf("remove: %v\n%s", err, out)
	}
	if log := readText(filepath.Join(bin, "log")); log != "" || !exists(pgFolder()) {
		t.Errorf("pg_ctl %q, folder there: %v", log, exists(pgFolder()))
	}
}

// The folder of the server is a real one, but the way to it leads through a link.
func TestRemoveStopsAtALinkOnTheWay(t *testing.T) {
	fakePostgres(t, "17.1")
	write(t, postgresPack.state(), map[string]string{"on": "x", "server/letter": "x"})
	elsewhere := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.Rename(stateFolder, elsewhere); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, stateFolder); err != nil {
		t.Skip(err)
	}
	if out, err := remove(t, "yes\n"); err == nil || !strings.Contains(err.Error(), "is a link") {
		t.Errorf("remove = %v\n%s", err, out)
	}
	if !exists(filepath.Join(elsewhere, "extras/postgres/server/letter")) || !postgresPack.on() {
		t.Error("something behind the link is gone")
	}
}

func TestSetupLeavesALink(t *testing.T) {
	fakePostgres(t, "17.1")
	elsewhere := t.TempDir()
	write(t, postgresPack.state(), map[string]string{"x": "x"})
	if err := os.Symlink(elsewhere, pgFolder()); err != nil {
		t.Skip(err)
	}
	var out bytes.Buffer
	if err := setupPostgres(t.Context(), newWalk(strings.NewReader("yes\nyes\nyes\n"), &out)); err == nil || !strings.Contains(err.Error(), "is a link") {
		t.Errorf("setup = %v\n%s", err, &out)
	}
	if left, _ := os.ReadDir(elsewhere); len(left) != 0 {
		t.Errorf("setup wrote behind the link: %v", left)
	}
}

func TestRemoveLeavesALink(t *testing.T) {
	bin := fakePostgres(t, "17.1")
	elsewhere := t.TempDir()
	write(t, elsewhere, map[string]string{"letter": "x"})
	write(t, postgresPack.state(), map[string]string{"on": "x"})
	if err := os.Symlink(elsewhere, pgFolder()); err != nil {
		t.Skip(err)
	}
	// It leads to another repo whose server runs.
	number := bystander(t, "postgres")
	onDisk(t, bin, answering(t, "127.0.0.1:0", "N"), number, here(t))
	write(t, bin, map[string]string{"folder": here(t) + "\n", "runs-on": here(t) + "\n", "parent": fmt.Sprintln(number)})
	_, err := remove(t, "yes\n")
	if err == nil || !regexp.MustCompile(`(?s)stop it first:\n  .*pg_ctl -D .* stop\n.*\n  rm `+regexp.QuoteMeta(filepath.ToSlash(pgFolder()))).MatchString(err.Error()) {
		t.Errorf("the server behind the link would go on running: %v", err)
	}
	if err == nil || !exists(filepath.Join(elsewhere, "letter")) || !exists(pgFolder()) || readText(filepath.Join(bin, "log")) != "" {
		t.Errorf("remove = %v, and the link, its folder or its server is gone", err)
	}
}

// steps runs step 3 and 4 with the stand-ins.
func steps(t *testing.T, bin, answers string) (string, pgServer, error) {
	t.Helper()
	var out bytes.Buffer
	s, _ := loadPostgres()
	s.Way, s.Programs = "programs", bin
	err := programSteps(t.Context(), newWalk(strings.NewReader(answers), &out), &s)
	return out.String(), s, err
}

func TestDamagedFolderIsReplacedOnlyAfterYes(t *testing.T) {
	bin := fakePostgres(t, "17.1")
	write(t, pgFolder(), map[string]string{"server.json": "{", "data/mine": "x"})
	out, _, err := steps(t, bin, "no\n")
	if !errors.Is(err, errStopped) || !exists(filepath.Join(pgData(), "mine")) {
		t.Fatalf("after no: %v, and the folder must be as before", err)
	}
	if !regexp.MustCompile(`(?m)^  First:   .*--pwfile.*\n  Command: .*initdb.* --pwfile=`).MatchString(out) {
		t.Errorf("the command needs a file, and nothing says who writes it:\n%s", out)
	}
	if !strings.Contains(out, "Delete:  "+filepath.ToSlash(pgFolder())+"\n") {
		t.Errorf("the question does not name the folder:\n%s", out)
	}
	if _, _, err := steps(t, bin, "yes\nno\n"); !errors.Is(err, errStopped) || exists(filepath.Join(pgData(), "mine")) {
		t.Errorf("after yes: %v", err)
	}
	if _, ok := loadPostgres(); !ok || len(unfinished()) != 0 {
		t.Errorf("a new folder: %v, left over: %v", ok, unfinished())
	}

	// A server may still use the damaged folder.
	write(t, pgFolder(), map[string]string{"server.json": "{"})
	write(t, pgData(), map[string]string{"postmaster.pid": fmt.Sprintf("%d\n%s\n0\n1\n", bystander(t, "postgres"), here(t))})
	if out, _, err := steps(t, bin, "yes\nyes\n"); err == nil || strings.Contains(out, "Do this") || !exists(pgFolder()) {
		t.Errorf("the folder may be in use: %v\n%s", err, out)
	}
}

// The port is free when setup looks, and taken when the server starts.
func TestPortTakenBeforeTheStart(t *testing.T) {
	bin := fakePostgres(t, "17.1")
	port, err := freePort()
	if err != nil {
		t.Fatal(err)
	}
	onDisk(t, bin, port, 0, "")
	go func() {
		for readText(filepath.Join(bin, "log")) == "" && t.Context().Err() == nil {
			time.Sleep(5 * time.Millisecond)
		}
		answering(t, address(port), "N") // somebody else
		write(t, bin, map[string]string{"taken": "", "refuse": ""})
	}()
	write(t, bin, map[string]string{"start": "until test -e \"$here/taken\"; do sleep 0.02; done\nexit 1\n"})
	write(t, bin, map[string]string{"start": strings.ReplaceAll(readText(filepath.Join(bin, "start")), "$here", bin)})
	out, s, err := steps(t, bin, "yes\nno\n")
	if !errors.Is(err, errStopped) || s.Port == port || !strings.Contains(out, "Once more, with another one") {
		t.Errorf("port %d then %d, %v\n%s", port, s.Port, err, out)
	}
	if strings.Count(out, "Do this now?") != 2 || !strings.Contains(out, "'-p "+strconv.Itoa(s.Port)+"'") {
		t.Errorf("want a second question with the new command:\n%s", out)
	}
}

// Our server hangs for a while. Its port must not be forgotten.
func TestHangingServerIsNotLost(t *testing.T) {
	bin := fakePostgres(t, "17.1")
	port, wake := hanging(t)
	old := onDisk(t, bin, port, bystander(t, "postgres"), here(t))
	write(t, bin, map[string]string{"start": "exit 1\n", "folder": here(t) + "\n", "runs-on": here(t) + "\n"})
	if _, _, err := steps(t, bin, "yes\n"); err == nil || !strings.Contains(err.Error(), "hangs") {
		t.Errorf("setup with a server that hangs: %v", err)
	}
	wake()
	if s, ok := loadPostgres(); !ok || s != old || s.ours(t.Context()) != nil {
		t.Errorf("the server goes on, and server.json has %+v, want %+v", s, old)
	}
}

func TestBrokenDatabases(t *testing.T) {
	bin := fakePostgres(t, "17.1")
	port, _ := freePort()
	onDisk(t, bin, port, 0, "")
	write(t, bin, map[string]string{"start": "exit 1\n"})
	_, _, err := steps(t, bin, "yes\n")
	if err == nil || !strings.Contains(err.Error(), "--remove") {
		t.Errorf("the server does not start: %v, want a way out", err)
	}
	out, err := remove(t, "yes\n")
	if err != nil || exists(pgFolder()) || strings.Contains(out, "This stops") {
		t.Errorf("the way out: %v\n%s", err, out)
	}
}

func TestOldNumberBlocksTheStart(t *testing.T) {
	bin := fakePostgres(t, "17.1")
	port, _ := freePort()
	number := bystander(t, "editor")
	onDisk(t, bin, port, number, here(t))
	write(t, bin, map[string]string{"start": "exit 1\n"})
	_, _, err := steps(t, bin, "yes\n")
	if err == nil || !strings.Contains(err.Error(), "--remove") || !strings.Contains(err.Error(), "editor") {
		t.Fatalf("the start fails because of a reused number: %v, want the program and --remove", err)
	}
	if out, err := remove(t, "yes\n"); err != nil || exists(pgFolder()) {
		t.Errorf("the way out does not work: %v\n%s", err, out)
	}
}

func TestTwoSetupsAtOnce(t *testing.T) {
	bin := fakePostgres(t, "17.1")
	var wg sync.WaitGroup
	errs, made := make([]error, 4), make([]pgServer, 4)
	for i := range errs {
		wg.Go(func() { _, made[i], errs[i] = steps(t, bin, "yes\nno\n") })
	}
	wg.Wait()
	s, ok := loadPostgres()
	if !ok || !exists(filepath.Join(pgData(), "PG_VERSION")) || len(unfinished()) != 0 {
		t.Errorf("one complete folder: %v, left over %v", ok, unfinished())
	}
	for i := range errs {
		if !errors.Is(errs[i], errStopped) || made[i].Password != s.Password {
			t.Errorf("setup %d: %v, and its password is that of the folder: %v", i, errs[i], made[i].Password == s.Password)
		}
	}
}

func TestInterruptedInitdbLeavesNothing(t *testing.T) {
	bin := fakePostgres(t, "17.1")
	write(t, bin, map[string]string{"initdb": "#!/bin/sh\nmkdir -p \"$2\"\nexec sleep 60\n"})
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		for len(unfinished()) == 0 && t.Context().Err() == nil {
			time.Sleep(5 * time.Millisecond)
		}
		cancel()
	}()
	s := pgServer{Way: "programs", Programs: bin}
	err := programSteps(ctx, newWalk(strings.NewReader("yes\n"), &bytes.Buffer{}), &s)
	if !errors.Is(err, errStopped) || exists(pgFolder()) || len(unfinished()) != 0 {
		t.Errorf("after Ctrl+C: %v, folder %v, left over %v", err, exists(pgFolder()), unfinished())
	}
}

func TestOldPostgresIsNamed(t *testing.T) {
	fakePostgres(t, "14.9 (Ubuntu 14.9-0ubuntu0.22.04.1)")
	var out bytes.Buffer
	_, err := choosePostgres(t.Context(), newWalk(strings.NewReader("yes\nno\n"), &out), pgServer{}, false)
	if !errors.Is(err, errStopped) {
		t.Errorf("choosePostgres = %v", err)
	}
	for _, want := range []string{"Postgres 14.9 is in ", "needs version 15 or later", "https://www.postgresql.org/download/"} {
		if strings.Count(out.String(), want) != 2 { // it looks twice
			t.Errorf("%q is not there each time:\n%s", want, &out)
		}
	}
}

func TestFindPrograms(t *testing.T) {
	for version, major := range map[string]int{"17.11 (Debian 17.11-0)": 17, "18beta1": 18, "15.0": 15} {
		bin := fakePostgres(t, version)
		if p, ok, unfit := findPrograms(t.Context(), 0); !ok || p.major != major || len(unfit) != 0 {
			t.Errorf("%s: %+v, %v, %v", version, p, ok, unfit)
		}
		if _, ok, unfit := findPrograms(t.Context(), 16); ok || len(unfit) != 1 {
			t.Errorf("%s for a folder of 16: %v, %v", version, ok, unfit)
		}
		os.Remove(filepath.Join(bin, "psql"))
		if _, ok, unfit := findPrograms(t.Context(), 0); ok || len(unfit) != 1 || !strings.Contains(unfit[0], "psql") {
			t.Errorf("%s without psql: %v, %v", version, ok, unfit)
		}
	}
}

// Docker is not here, so a script stands in for it. This checks which commands the
// container way sends and in which order, not that they work.
func fakeDocker(t *testing.T) (bin string) {
	t.Helper()
	bin = fakePostgres(t, "14.0")
	write(t, bin, map[string]string{"docker": `#!/bin/sh
here=$(dirname "$0")
echo "$@" >> "$here/docker.log"
test -e "$here/broken" && exit 1
case "$1 $2" in
"image inspect") test -e "$here/image" ;;
"pull "*) touch "$here/image" ;;
"run "*) test -n "$POSTGRES_PASSWORD" || exit 1
  for a; do case "$a" in golings.folder=*) printf 'true postgres %s' "${a#golings.folder=}" > "$here/container" ;; esac; done ;;
"container inspect") cat "$here/container" ;;
"rm "*) rm "$here/container" ;;
esac
`})
	if err := os.Chmod(filepath.Join(bin, "docker"), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func containerUp(t *testing.T, bin string) pgServer {
	t.Helper()
	if tool, problem := findTool(t.Context()); tool != "docker" || problem != "" {
		t.Fatalf("findTool = %q, %q", tool, problem)
	}
	port, err := freePort()
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(bin, "docker.log")
	go func() { // the server of the container comes up after a while
		for !strings.Contains(readText(log), "\nrun ") && t.Context().Err() == nil {
			time.Sleep(10 * time.Millisecond)
		}
		answering(t, address(port), "N")
	}()
	var out bytes.Buffer
	s := pgServer{Way: "container", Tool: "docker"}
	if err := containerSteps(t.Context(), newWalk(strings.NewReader("yes\nyes\n"), &out), &s); err != nil {
		t.Fatalf("%v\n%s", err, &out)
	}
	if saved, ok := loadPostgres(); !ok || saved != s || s.Port != port {
		t.Fatalf("saved %+v, %v, want %+v", saved, ok, s)
	}
	if strings.Contains(out.String()+readText(log), s.Password) {
		t.Errorf("the password is shown:\n%s", &out)
	}
	run := regexp.MustCompile(`(?m)^run .*$`).FindString(readText(log))
	for _, want := range []string{"--publish " + address(port) + ":5432", "--label golings.pack=postgres --label golings.folder=/"} {
		if !strings.Contains(run, want) {
			t.Errorf("%q, want %q", run, want)
		}
	}
	if !regexp.MustCompile(`^golings-postgres-[a-z0-9]{12}$`).MatchString(s.Container) {
		t.Errorf("the container is called %q", s.Container)
	}
	return s
}

func TestContainer(t *testing.T) {
	bin := fakeDocker(t)
	s := containerUp(t, bin)
	if err := s.ours(t.Context()); err != nil {
		t.Errorf("our container: %v", err)
	}
	if out, err := remove(t, "yes\n"); err != nil || exists(postgresPack.state()) || !strings.HasSuffix(readText(filepath.Join(bin, "docker.log")), "\nrm --force --volumes "+s.Container+"\n") {
		t.Errorf("remove: %v\n%s\n%s", err, out, readText(filepath.Join(bin, "docker.log")))
	}
}

// A copy of the repo has the same server.json, and the name may belong to anybody.
// throughALink makes the temporary folders of t lie behind a link, as they do on
// a Mac, and returns the link.
func throughALink(t *testing.T) (link string) {
	t.Helper()
	link = filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Fatal(err)
	}
	return link
}

// The way to the repo leads through a link. The folder has one name before and after
// it is made, or our own container counts as that of somebody else.
func TestRepoBehindALink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-ins are shell scripts, and a link needs special rights")
	}
	link := throughALink(t)
	t.Run("container", func(t *testing.T) {
		t.Setenv("TMPDIR", link)
		TestContainer(t)
	})
	t.Run("programs", func(t *testing.T) {
		t.Setenv("TMPDIR", link)
		TestFindPrograms(t)
	})
	t.Run("another repo under the same name", func(t *testing.T) {
		bin := fakeDocker(t)
		one, two, name := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "repo")
		if err := os.Symlink(one, name); err != nil {
			t.Fatal(err)
		}
		t.Chdir(name)
		s := containerUp(t, bin)
		if err := s.ours(t.Context()); err != nil {
			t.Errorf("our container: %v", err)
		}
		// Now the name leads to a copy of the repo, with the same server.json.
		if err := os.CopyFS(two, os.DirFS(one)); err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(os.Remove(name), os.Symlink(two, name)); err != nil {
			t.Fatal(err)
		}
		t.Chdir(name)
		if err := s.ours(t.Context()); err == nil || !strings.Contains(err.Error(), "left alone") {
			t.Errorf("the container of the original counts as that of the copy: %v", err)
		}
	})
}

func TestContainerOfSomebodyElse(t *testing.T) {
	for _, labels := range []string{"true postgres /another/copy", "true  ", "true mysql /x"} {
		bin := fakeDocker(t)
		s := containerUp(t, bin)
		write(t, bin, map[string]string{"container": labels})
		if err := s.ours(t.Context()); err == nil {
			t.Errorf("a container with %q counts as ours", labels)
		}
		out, err := remove(t, "yes\n")
		if err != nil || !strings.Contains(out, "left alone") || strings.Contains(readText(filepath.Join(bin, "docker.log")), "\nrm ") || exists(pgFolder()) {
			t.Errorf("a container with %q: %v\n%s", labels, err, out)
		}
	}
	bin := fakeDocker(t)
	containerUp(t, bin)
	write(t, bin, map[string]string{"broken": ""})
	if out, err := remove(t, "yes\n"); err == nil || !exists(pgFolder()) {
		t.Errorf("Docker does not work, so the container would be forgotten: %v\n%s", err, out)
	}
}

func TestSetupHelpAndNothingDone(t *testing.T) {
	extrasRepo(t)
	for _, a := range []string{"--help", "-h"} {
		var out bytes.Buffer
		if err := setup(t.Context(), []string{a}, nil, &out); err != nil || !strings.HasPrefix(out.String(), "usage: ") {
			t.Errorf("setup %s: %v\n%s", a, err, &out)
		}
	}
	var out bytes.Buffer
	w := newWalk(strings.NewReader(""), &out)
	w.end(postgresPack, errStopped, false)
	w.did = true
	w.end(postgresPack, errStopped, false)
	if got := out.String(); strings.Count(got, "Nothing was done") != 1 || strings.Count(got, "stays") != 1 {
		t.Errorf("the two endings:\n%s", got)
	}
}
