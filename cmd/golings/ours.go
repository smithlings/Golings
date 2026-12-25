package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Nothing is stopped or deleted here unless it is proven to be ours at that
// moment. A port, a file and a process number prove nothing: each of them can
// belong to somebody else by now.

// advice is an error that says itself what to do next.
type advice struct{ error }

func advise(format string, args ...any) error { return advice{fmt.Errorf(format, args...)} }

// sameFolder follows links. A folder that is not there is not the same as any.
func sameFolder(a, b string) bool {
	x, err1 := os.Stat(a)
	y, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(x, y)
}

// ours returns nil when the server at our port is the one that setup made for
// this folder. Otherwise the error says what is there.
func (s pgServer) ours(ctx context.Context) error {
	if s.Way == "container" {
		return s.oursInContainer(ctx)
	}
	if !postgresAnswers(s.Port) {
		return errors.New("it is not running")
	}
	out, err := s.psql(ctx, "SHOW data_directory;\n") // only for the message
	if err != nil {
		return err
	}
	if !s.seesOurFolder(ctx) {
		return fmt.Errorf("it is not running. The server on port %d uses another folder, %s, so it is left alone", s.Port, strings.TrimRight(out, "\r\n"))
	}
	return nil
}

// seesOurFolder makes an empty file with a random name in our data folder and asks
// the server whether it is there. The path in data_directory proves nothing: after
// a rename the server goes on naming the old one, and a copy can be there by now.
func (s pgServer) seesOurFolder(ctx context.Context) bool {
	name := "golings-" + strings.ToLower(rand.Text())
	file := filepath.Join(pgData(), name)
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		return false
	}
	defer os.Remove(file)
	out, err := s.psql(ctx, "SELECT (pg_stat_file('"+name+"', true)).size IS NOT NULL;\n")
	return err == nil && strings.TrimSpace(out) == "t"
}

// psql runs a script with our password, so an answer shows that the server
// knows it. The error is one line.
func (s pgServer) psql(ctx context.Context, script string) (string, error) {
	psql := exe(s.Programs, "psql")
	if _, err := os.Stat(psql); err != nil {
		return "", fmt.Errorf("%s is missing, and without it golings cannot tell whose server is on port %d", filepath.ToSlash(psql), s.Port)
	}
	cmd := prepare(ctx, []string{"PGPASSWORD=" + s.Password, "PGSSLMODE=disable", "PGCONNECT_TIMEOUT=5"}, psql,
		"-X", "-A", "-t", "-w", "-v", "ON_ERROR_STOP=1", "-h", "127.0.0.1", "-p", strconv.Itoa(s.Port), "-U", s.User, "-d", "postgres")
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("it is not running. The server on port %d does not take our password, so it is left alone", s.Port)
	}
	return string(out), nil
}

// pidFile is what a server writes into postmaster.pid in its folder.
type pidFile struct {
	process int
	folder  string
	started int64
	port    int
}

func pidPath() string { return filepath.Join(pgData(), "postmaster.pid") }

func readPidFile(path string) (p pidFile, there bool) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return p, false
	}
	lines := append(strings.Split(string(data), "\n"), "", "", "", "")
	p.process, _ = strconv.Atoi(strings.TrimSpace(lines[0]))
	p.folder = strings.TrimRight(lines[1], "\r")
	p.started, _ = strconv.ParseInt(strings.TrimSpace(lines[2]), 10, 64)
	p.port, _ = strconv.Atoi(strings.TrimSpace(lines[3]))
	return p, true
}

// canStop returns nil when pg_ctl would stop our server and nothing else. pg_ctl
// sends a signal to the number in postmaster.pid, so this has to be the number of
// the server that has just taken our password.
func (s pgServer) canStop(ctx context.Context) error {
	if err := s.ours(ctx); err != nil {
		return err
	}
	p, there := readPidFile(pidPath())
	if !there || p.process <= 0 {
		return errors.New("it runs, but postmaster.pid does not name its process")
	}
	if runtime.GOOS == "windows" { // there is no ps
		out, err := s.psql(ctx, "SELECT floor(extract(epoch FROM pg_postmaster_start_time()));\n")
		began, bad := strconv.ParseInt(strings.TrimSpace(out), 10, 64)
		if err != nil || bad != nil || began < p.started || began > p.started+5 || !isPostgres(programOf(ctx, p.process)) {
			return errors.New("it runs, but postmaster.pid may name another process")
		}
		return nil
	}
	// The process that answers a login is a child of the server.
	out, err := s.psql(ctx, "SELECT pg_backend_pid() AS backend \\gset\n\\setenv GOLINGS_BACKEND :backend\n\\! ps -o ppid= -p \"$GOLINGS_BACKEND\"\n")
	parent, bad := strconv.Atoi(strings.TrimSpace(out))
	if err != nil || bad != nil || parent != p.process {
		return errors.New("it runs, but postmaster.pid names another process")
	}
	return nil
}

// programOf returns the name of a running process, "" when there is none, and
// "?" when nobody can tell.
func programOf(ctx context.Context, process int) string {
	number := strconv.Itoa(process)
	if runtime.GOOS == "windows" {
		out, err := command(ctx, "tasklist", "/FI", "PID eq "+number, "/FO", "CSV", "/NH")
		if err != nil {
			return "?"
		}
		if name, _, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(out), `"`), `","`+number+`"`); ok {
			return name
		}
		return ""
	}
	out, err := command(ctx, "ps", "-o", "comm=", "-p", number)
	if name := strings.TrimSpace(out); err == nil && name != "" {
		return filepath.Base(name)
	}
	// ps ends with 1 and no text when there is no such process.
	if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.ExitCode() == 1 && strings.TrimSpace(out) == "" {
		return ""
	}
	return "?"
}

func isPostgres(program string) bool {
	return strings.HasPrefix(program, "postgres") || strings.HasPrefix(program, "postmaster")
}

// notALink refuses to remove anything behind a link, because it may lead to the
// folder of another repo. A server that runs there needs the link to be stopped.
func notALink(ctx context.Context) error {
	if !isLink(pgFolder()) {
		return nil
	}
	stop := ""
	if s, ok := loadPostgres(); ok && s.canStop(ctx) == nil {
		stop = "\nA server runs there. If only this pack uses it, stop it first:\n  " + s.stopLine()
	}
	return advise("%s is a link, and setup makes a folder there. golings leaves it alone.%s\nThen delete the link yourself:\n  %s", filepath.ToSlash(pgFolder()), stop, removeLine(pgFolder()))
}

// removeLine is the command that deletes one file or link.
func removeLine(path string) string {
	if runtime.GOOS == "windows" {
		return "del " + line(path)
	}
	return "rm " + line(path)
}

// folderFree returns nil when no server can be running on our folder. A server
// that is ours has been stopped before this.
func folderFree(ctx context.Context) error {
	if err := notALink(ctx); err != nil {
		return err
	}
	p, there := readPidFile(pidPath())
	if !there {
		return nil
	}
	if p.process > 0 {
		// A copied folder brings the file of the server that runs on the original, and
		// the original has the same one. After a rename there is nothing at the old path.
		if original, there := readPidFile(filepath.Join(p.folder, "postmaster.pid")); there && p.folder != "" &&
			original.process == p.process && !sameFolder(p.folder, pgData()) {
			return nil
		}
		if program := programOf(ctx, p.process); program == "" || program != "?" && !isPostgres(program) {
			return nil
		}
	}
	return advise(`a Postgres server may be running on %s, and golings cannot prove that it is the
one of this pack. So nothing was stopped or deleted. Delete this file yourself:
  %s
No other program notices. Only a server on this very folder misses it, and ends by itself
within two minutes. Then run this again`, filepath.ToSlash(pgFolder()), removeLine(pidPath()))
}

// The labels of our container. The folder keeps a copy of the repo apart from
// the original, because the copy has the same server.json.
const (
	packLabel   = "golings.pack=postgres"
	folderLabel = "golings.folder"
)

func ownFolder() (string, error) {
	path, err := realPath(postgresPack.state())
	return filepath.ToSlash(path), err
}

// realPath is the full path without links. The end of it need not be there yet: a
// folder has the same name before and after it is made. On a Mac, /var is a link.
func realPath(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(path)
	if !errors.Is(err, fs.ErrNotExist) || isLink(path) || filepath.Dir(path) == path {
		return real, err
	}
	parent, err := realPath(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, filepath.Base(path)), nil
}

var errNoContainer = errors.New("it is not running")

// labelled returns whether our container runs. The error is errNoContainer when
// there is none, and says so when the one with this name is not ours.
func (s pgServer) labelled(ctx context.Context) (running bool, err error) {
	if s.Container == "" {
		return false, errNoContainer
	}
	const format = `{{.State.Running}} {{index .Config.Labels "golings.pack"}} {{index .Config.Labels "` + folderLabel + `"}}`
	out, err := command(ctx, s.Tool, "container", "inspect", "--format", format, s.Container)
	if err != nil {
		if _, works := command(ctx, s.Tool, "info"); works != nil {
			return false, advise("%s does not work now, so golings cannot look at the container %s. Nothing was stopped or deleted. Start %s and run this again", s.Tool, s.Container, s.Tool)
		}
		return false, errNoContainer
	}
	own, err := ownFolder()
	if err != nil {
		return false, err
	}
	state, labels, _ := strings.Cut(strings.TrimSpace(out), " ")
	if labels != "postgres "+own {
		return false, fmt.Errorf("the container %s does not have the labels of this folder, so it is left alone", s.Container)
	}
	return state == "true", nil
}

func (s pgServer) oursInContainer(ctx context.Context) error {
	running, err := s.labelled(ctx)
	if err != nil {
		return err
	}
	if !running || !postgresAnswers(s.Port) {
		return errNoContainer
	}
	return nil
}

// unfinished are the folders of setups that were killed. Each setup makes one
// with a name of its own and renames it when it is complete.
func unfinished() []string {
	found, _ := filepath.Glob(filepath.Join(postgresPack.state(), "unfinished-*"))
	return found
}

// numberInUse explains why Postgres refuses to start: its old postmaster.pid has
// the number of a process that runs. It returns nil when that is not the reason.
func numberInUse(ctx context.Context) error {
	p, there := readPidFile(pidPath())
	if there && p.process > 0 {
		if program := programOf(ctx, p.process); program != "" {
			return advise("Postgres does not start, because an old postmaster.pid in %s has the number %d, and a running program (%s) has this number now. golings leaves that program alone. If it is the server of this pack and it hangs, wait and run this again. Otherwise start over with: %s --remove",
				filepath.ToSlash(pgData()), p.process, program, postgresPack.setupCommand())
		}
	}
	return nil
}

// waitFor asks again until check returns nil, for a server that is starting.
func waitFor(ctx context.Context, limit time.Duration, check func() error) error {
	for end := time.Now().Add(limit); ; time.Sleep(500 * time.Millisecond) {
		if err := check(); err == nil || ctx.Err() != nil || time.Now().After(end) {
			return err
		}
	}
}
