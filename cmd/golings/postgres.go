package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The pack postgres runs against a server of its own: its own folder or
// container, port, user and password. Nothing here looks for a database that is
// on the computer already, and no command names one.
var postgresPack = &pack{
	name:     "postgres",
	teaches:  "what is different when you come from SQLite, transactions at the same time, changing a busy table, finding out why a query is slow",
	needs:    "the Postgres programs (15 or later) or Docker or Podman, and about 100 MB of disk",
	download: "1 to 9 MB for the Go driver. If you do not have the Postgres programs: about 20 MB with apt, or 120 MB as a container image",
}

func init() {
	postgresPack.setup, postgresPack.remove, postgresPack.missing = setupPostgres, removePostgres, postgresMissing
}

const (
	oldestPostgres = 15
	firstPort      = 54329                                  // far from 5432, where a database of the learner may be
	postgresImage  = "docker.io/library/postgres:17-alpine" // Podman asks for a registry otherwise
	postgresUser   = "golings"
)

// pgServer is what setup made. The tests read it too (internal/pgtest in the
// pack), so the names in the file are part of the behaviour.
type pgServer struct {
	Way       string `json:"way"` // "programs" or "container"
	Port      int    `json:"port"`
	User      string `json:"user"`
	Password  string `json:"password"`
	Programs  string `json:"programs,omitempty"`  // the folder with initdb and pg_ctl
	Tool      string `json:"tool,omitempty"`      // docker or podman
	Container string `json:"container,omitempty"` // its name
}

func pgFolder() string { return filepath.Join(postgresPack.state(), "server") }
func pgData() string   { return filepath.Join(pgFolder(), "data") }
func pgLog() string    { return filepath.Join(pgFolder(), "log.txt") }

func loadPostgres() (s pgServer, ok bool) { return loadServer(pgFolder()) }

func loadServer(folder string) (s pgServer, ok bool) {
	data, err := os.ReadFile(filepath.Join(folder, "server.json"))
	return s, err == nil && json.Unmarshal(data, &s) == nil && s.Port > 0
}

// save writes the file under another name first, so that a stop halfway leaves
// the old one or the new one.
func (s pgServer) save(folder string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	path := filepath.Join(folder, "server.json")
	// It holds the password.
	if err := os.WriteFile(path+".new", append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// postgresAnswers reports whether a Postgres server is ready at port. It asks
// for encryption, which a server answers with one letter before any login. An
// open port is not enough: the one of a container opens before the server does.
func postgresAnswers(port int) bool {
	conn, err := net.DialTimeout("tcp", address(port), 2*time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := conn.Write([]byte{0, 0, 0, 8, 4, 210, 22, 47}); err != nil {
		return false
	}
	var letter [1]byte
	_, err = io.ReadFull(conn, letter[:])
	return err == nil && (letter[0] == 'S' || letter[0] == 'N')
}

func address(port int) string { return net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) }

func postgresMissing() string {
	s, ok := loadPostgres()
	if !ok {
		return "the Postgres server of this pack, which is not set up. Set it up with: " + postgresPack.setupCommand()
	}
	if s.ours(context.Background()) != nil {
		return "the Postgres server of this pack, which is not running. Start it with: " + postgresPack.setupCommand()
	}
	return ""
}

// command runs a program and returns what it printed. The error holds the last
// lines of that, because they say why.
func command(ctx context.Context, program string, args ...string) (string, error) {
	return commandWith(ctx, nil, program, args...)
}

func prepare(ctx context.Context, env []string, program string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, program, args...)
	// Variables such as PGPORT and PGSERVICE point to a database of the learner.
	cmd.Env = slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(v, "PG") })
	cmd.Env = append(cmd.Env, env...)
	// Ctrl+C reaches the program too, and initdb cleans up after itself.
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

func commandWith(ctx context.Context, env []string, program string, args ...string) (string, error) {
	out, err := prepare(ctx, env, program, args...).CombinedOutput()
	// The server that pg_ctl starts may keep the output open. That is no failure.
	if err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		return string(out), fmt.Errorf("%s: %w\n%s", filepath.Base(program), err, strings.Join(lines[max(0, len(lines)-8):], "\n"))
	}
	return string(out), nil
}

// line writes a command as a learner can paste it.
func line(program string, args ...string) string {
	words := []string{filepath.ToSlash(program)}
	for _, a := range args {
		if a == "" || strings.ContainsAny(a, " \t'\"{}$*;&|<>()") {
			a = "'" + a + "'"
		}
		words = append(words, a)
	}
	if strings.ContainsAny(words[0], " ") {
		words[0] = "'" + words[0] + "'"
	}
	return strings.Join(words, " ")
}

// exe is a program of Postgres in folder dir.
func exe(dir, name string) string {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(dir, name)
}

// pgPlaces are the folders where installers put the Postgres programs. On
// Debian they are not on the PATH.
var pgPlaces = []string{
	"/usr/lib/postgresql/*/bin",
	"/usr/pgsql-*/bin",
	"/opt/homebrew/opt/postgresql@*/bin",
	"/usr/local/opt/postgresql@*/bin",
	"/Applications/Postgres.app/Contents/Versions/*/bin",
	`C:\Program Files\PostgreSQL\*\bin`,
}

type programs struct {
	dir, version string // version is such as 17.11
	major        int
}

// findPrograms returns the newest Postgres programs, or those of one major
// version when major is not 0: a server cannot use the folder of another one.
// unfit says which others were found and why they do not do.
func findPrograms(ctx context.Context, major int) (best programs, ok bool, unfit []string) {
	var dirs []string
	if p, err := exec.LookPath("initdb"); err == nil {
		// A link in /usr/bin leads to the folder that has pg_ctl and postgres too.
		if real, err := filepath.EvalSymlinks(p); err == nil {
			p = real
		}
		dirs = append(dirs, filepath.Dir(p))
	}
	for _, pattern := range pgPlaces {
		found, _ := filepath.Glob(pattern)
		dirs = append(dirs, found...)
	}
	for i, dir := range dirs {
		if _, err := os.Stat(exe(dir, "pg_ctl")); err != nil {
			continue
		}
		if slices.ContainsFunc(dirs[:i], func(d string) bool { return sameFolder(d, dir) }) {
			continue // another name of a folder that was looked at
		}
		out, err := command(ctx, exe(dir, "postgres"), "--version") // postgres (PostgreSQL) 17.11 (Debian ...)
		words := strings.Fields(out)
		if err != nil || len(words) < 3 {
			continue
		}
		p := programs{dir: dir, version: words[2]}
		digits := strings.IndexFunc(p.version+".", func(r rune) bool { return r < '0' || r > '9' })
		p.major, _ = strconv.Atoi(p.version[:digits]) // 17.11 and 18beta1
		_, err = os.Stat(exe(dir, "psql"))
		switch {
		case p.major < oldestPostgres:
			unfit = append(unfit, fmt.Sprintf("Postgres %s is in %s, and the pack needs version %d or later", p.version, filepath.ToSlash(dir), oldestPostgres))
		case major != 0 && p.major != major:
			unfit = append(unfit, fmt.Sprintf("Postgres %s is in %s, and the folder of the server needs version %d", p.version, filepath.ToSlash(dir), major))
		case err != nil:
			unfit = append(unfit, fmt.Sprintf("Postgres %s is in %s, but psql is not, and the pack needs it", p.version, filepath.ToSlash(dir)))
		case p.major > best.major:
			best, ok = p, true
		}
	}
	slices.Sort(unfit)
	return best, ok, slices.Compact(unfit)
}

// findTool returns docker or podman when it works for this user.
func findTool(ctx context.Context) (tool, problem string) {
	for _, t := range []string{"docker", "podman"} {
		if _, err := exec.LookPath(t); err != nil {
			continue
		}
		if _, err := command(ctx, t, "info"); err != nil {
			problem = t + " is here, but \"" + t + " info\" fails, so it cannot be used"
			continue
		}
		return t, ""
	}
	return "", problem
}

// howToInstall is for the learner to run. golings never does.
func howToInstall(goos string) string {
	switch goos {
	case "darwin":
		return "brew install postgresql@17"
	case "windows":
		return "winget install PostgreSQL.PostgreSQL.17"
	}
	return "sudo apt install postgresql        (Debian, Ubuntu)\nsudo dnf install postgresql-server (Fedora)"
}

const pgWhy = `The exercises need a real Postgres server. golings starts one with its own folder,
port and password. For that it needs the Postgres programs, or a container with them.`

func setupPostgres(ctx context.Context, w *walk) error {
	w.of = 5
	if err := notALink(ctx); err != nil {
		return err
	}
	s, made := loadPostgres()
	var err error
	if s, err = choosePostgres(ctx, w, s, made); err != nil {
		return err
	}
	if err := downloadDriver(ctx, w); err != nil {
		return err
	}
	if s.Way == "container" {
		err = containerSteps(ctx, w, &s)
	} else {
		err = programSteps(ctx, w, &s)
	}
	if err != nil {
		return err
	}

	w.heading("a real test", "Two connections write and read a table in the server, which is removed again. It installs\nnothing, so there is no question.")
	args := []string{"-C", postgresPack.dir(), "run", "./internal/try"}
	w.say("  Command: %s", line("go", args...))
	w.say("           The first time, Go builds the driver, which can take a minute.")
	out, err := command(ctx, "go", args...)
	if ctx.Err() != nil {
		return errStopped
	}
	if err != nil {
		return fmt.Errorf("the test of the server failed: %w", err)
	}
	w.say("  Done:    %s", strings.TrimSpace(out))
	w.say("\nThe server runs until you stop it or restart the computer. Setup starts it again.")
	w.say("To stop it while it runs: %s", s.stopLine())
	return nil
}

// choosePostgres is step 1: programs or container. It changes nothing.
func choosePostgres(ctx context.Context, w *walk, s pgServer, made bool) (pgServer, error) {
	w.heading("the Postgres programs, or a container", pgWhy)
	if made && s.Way == "container" {
		w.say("  Check:   set up earlier with %s", s.Tool)
		return s, nil
	}
	if made {
		major, _ := strconv.Atoi(strings.TrimSpace(readText(filepath.Join(pgData(), "PG_VERSION"))))
		p, ok, unfit := findPrograms(ctx, major)
		if !ok {
			for _, u := range unfit {
				w.say("  Check:   %s", u)
			}
			return s, advise("the folder of the server was made with Postgres %d, and its programs are not here. Install them again, or start over with: %s --remove", major, postgresPack.setupCommand())
		}
		w.say("  Check:   Postgres %s is in %s", p.version, filepath.ToSlash(p.dir))
		s.Programs = p.dir
		return s, nil
	}
	for {
		p, hasPrograms, unfit := findPrograms(ctx, 0)
		if hasPrograms && os.Geteuid() == 0 {
			hasPrograms = false
			w.say("  Check:   Postgres %s is here, but it refuses to run as root. Use an ordinary user, or a container.", p.version)
		}
		tool, problem := findTool(ctx)
		if hasPrograms {
			w.say("  Check:   Postgres %s is in %s", p.version, filepath.ToSlash(p.dir))
		}
		if tool != "" {
			w.say("  Check:   %s works. The way with a container is untested: nobody has run it for", tool)
			w.say("           golings yet, so choose the programs if you have both.")
		}
		byPrograms, byContainer := pgServer{Way: "programs", Programs: p.dir}, pgServer{Way: "container", Tool: tool}
		switch {
		case hasPrograms && tool != "":
			for {
				a, err := w.ask(ctx, "  Which one? 1 for the programs, 2 for the container, no to stop: ")
				switch {
				case err != nil:
					return s, err
				case a == "1":
					return byPrograms, nil
				case a == "2":
					return byContainer, nil
				case a == "no" || a == "n":
					return s, errStopped
				}
			}
		case hasPrograms:
			return byPrograms, nil
		case tool != "":
			return byContainer, w.yes(ctx, "  Use the container?")
		}
		for _, u := range unfit {
			w.say("  Check:   %s", u)
		}
		w.say("  Check:   no Postgres programs from version %d on, and no Docker or Podman that works", oldestPostgres)
		if problem != "" {
			w.say("           (%s)", problem)
		}
		w.say("  Command: %s", strings.ReplaceAll(howToInstall(runtime.GOOS), "\n", "\n           "))
		w.say("           These install the version of your system. If it is older than %d, there are newer", oldestPostgres)
		w.say("           ones at https://www.postgresql.org/download/")
		w.say("  This one is for you: golings does not install programs on your system. Run it in")
		w.say("  another window, or install Docker or Podman. On Debian and Ubuntu it also starts a")
		w.say("  database of the system, on port 5432. The exercises do not use that one.")
		if err := w.yes(ctx, "  Is it installed, and shall I look again?"); err != nil {
			return s, err
		}
	}
}

func downloadDriver(ctx context.Context, w *walk) error {
	return postgresPack.downloadStep(ctx, w, "the Go driver",
		"The exercises talk to Postgres through pgx, the usual driver. It goes into the module\ncache of Go.")
}

const pgSettings = `
# Added by golings. Only programs on this computer can connect, and there is no
# socket.
listen_addresses = '127.0.0.1'
unix_socket_directories = ''

# NEVER do this with data that you need. After a power cut or a crash of the
# computer the databases can be broken for good. Here they are only for tests, and
# this way the server writes much less to the disk.
fsync = off
synchronous_commit = off
full_page_writes = off
wal_level = minimal
max_wal_senders = 0
wal_init_zero = off
max_wal_size = 64MB
min_wal_size = 32MB
checkpoint_timeout = 30min
autovacuum = off
`

// settings returns pgSettings as options for the server in a container. The first
// two would make it unreachable there.
func settings() (options []string) {
	for l := range strings.Lines(pgSettings) {
		name, value, ok := strings.Cut(strings.TrimSpace(l), " = ")
		if ok && !strings.HasPrefix(name, "#") && name != "listen_addresses" && name != "unix_socket_directories" {
			options = append(options, "-c", name+"="+value)
		}
	}
	return options
}

// newFolder makes the folder of the server under a name that no other setup has,
// and gives it its real name when it is complete. So two setups at once do not
// disturb each other, and a folder with the real name is never half done.
func newFolder(ctx context.Context, temporary string, fill func() error) error {
	if err := os.MkdirAll(temporary, 0o700); err != nil {
		return err
	}
	defer os.RemoveAll(temporary)
	if err := fill(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, broken := os.Stat(pgFolder()); broken == nil {
		if _, ok := loadPostgres(); ok {
			return nil // another setup was faster, and its folder is as good
		}
		if err := folderFree(ctx); err != nil {
			return err
		}
		// Moved away first, because another setup may have put a good one there since.
		old := temporary + "-old"
		defer os.RemoveAll(old)
		if err := os.Rename(pgFolder(), old); err != nil {
			return err
		}
		if _, ok := loadServer(old); ok {
			return os.Rename(old, pgFolder())
		}
	}
	err := os.Rename(temporary, pgFolder())
	if _, ok := loadPostgres(); ok {
		return nil
	}
	return err
}

// damaged returns the folder that a new one would replace, or "".
func damaged() string {
	if _, err := os.Lstat(pgFolder()); err != nil {
		return ""
	}
	if _, ok := loadPostgres(); ok {
		return ""
	}
	return filepath.ToSlash(pgFolder())
}

func programSteps(ctx context.Context, w *walk, s *pgServer) error {
	temporary := filepath.Join(postgresPack.state(), "unfinished-"+strings.ToLower(rand.Text()[:8]))
	data, password := filepath.Join(temporary, "data"), filepath.Join(temporary, "password")
	initArgs := []string{"-D", filepath.ToSlash(data), "--username=" + postgresUser, "--pwfile=" + filepath.ToSlash(password),
		"--auth=scram-sha-256", "--encoding=UTF8", "--locale=C", "--no-sync"}
	if damaged() != "" {
		if err := folderFree(ctx); err != nil {
			return err
		}
	}
	err := w.step(ctx, step{
		title: "a folder for the server",
		why:   "A server keeps its databases in a folder. This one is only for the exercises, about\n40 MB, inside .golings, which git ignores. It does not touch a database that you have. The\nserver is set to write little to the disk, which is right only for data that nobody needs.",
		check: func() (string, bool) {
			if d := damaged(); d != "" {
				return d + " is there, but its server.json cannot be read", false
			}
			if _, ok := loadPostgres(); !ok {
				return "there is none yet", false
			}
			return filepath.ToSlash(pgFolder()) + " is there", true
		},
		deletes: damaged(),
		first:   "golings writes a new password into the file that --pwfile names.",
		command: line(exe(s.Programs, "initdb"), initArgs...) + "\nThen the folder gets the name server.",
		do: func(ctx context.Context) error {
			return newFolder(ctx, temporary, func() error {
				port, err := freePort()
				if err != nil {
					return err
				}
				s.Port, s.User, s.Password = port, postgresUser, rand.Text()
				if err := os.WriteFile(password, []byte(s.Password+"\n"), 0o600); err != nil {
					return err
				}
				if _, err := command(ctx, exe(s.Programs, "initdb"), initArgs...); err != nil {
					return err
				}
				if err := os.Remove(password); err != nil {
					return err
				}
				conf, err := os.OpenFile(filepath.Join(data, "postgresql.conf"), os.O_APPEND|os.O_WRONLY, 0)
				if err != nil {
					return err
				}
				_, err = conf.WriteString(pgSettings)
				if err := errors.Join(err, conf.Close()); err != nil {
					return err
				}
				return s.save(temporary)
			})
		},
	})
	if err != nil {
		return err
	}
	found, _ := loadPostgres() // maybe that of another setup
	found.Programs, *s = s.Programs, found
	for {
		err := startStep(ctx, w, s)
		if !errors.Is(err, errPortTaken) {
			return err
		}
		w.say("  Port %d was taken in the meantime. Once more, with another one.", s.Port)
		w.number-- // the same step again
	}
}

func startOver() string {
	return "The databases hold nothing that you need. To start over: " + postgresPack.setupCommand() + " --remove"
}

var errPortTaken = errors.New("the port is taken")

func startStep(ctx context.Context, w *walk, s *pgServer) (err error) {
	if s.ours(ctx) != nil && !portFree(s.Port) {
		if s.Port, err = freePort(); err != nil {
			return err
		}
	}
	startArgs := []string{"-D", filepath.ToSlash(pgData()), "-l", filepath.ToSlash(pgLog()), "-o", "-p " + strconv.Itoa(s.Port), "-w", "start"}
	err = w.step(ctx, step{
		title:   "the server",
		why:     "The exercises connect to it. It listens on port " + strconv.Itoa(s.Port) + ", for this computer only. It does\nnot start with the computer.",
		check:   func() (string, bool) { return s.status(ctx) },
		command: line(exe(s.Programs, "pg_ctl"), startArgs...),
		do: func(ctx context.Context) error {
			_, err := command(ctx, exe(s.Programs, "pg_ctl"), startArgs...)
			// A new port counts only when the server on our folder has it, also after
			// Ctrl+C. An older server that hangs still has the old one.
			if p, there := readPidFile(pidPath()); there && p.port == s.Port {
				if err := s.save(pgFolder()); err != nil {
					return err
				}
			}
			switch {
			case err == nil || s.ours(ctx) == nil: // or another setup was faster
				return nil
			case ctx.Err() != nil:
				return err
			}
			if blocked := numberInUse(ctx); blocked != nil {
				return blocked
			}
			if !portFree(s.Port) {
				return errPortTaken
			}
			return advise("%w\nThe log of the server is %s\n%s", err, filepath.ToSlash(pgLog()), startOver())
		},
	})
	if err != nil {
		return err
	}
	return s.save(pgFolder()) // the programs may be in another place now
}

func (s pgServer) status(ctx context.Context) (string, bool) {
	if err := s.ours(ctx); err != nil {
		return err.Error(), false
	}
	return fmt.Sprintf("it answers on port %d", s.Port), true
}

func containerSteps(ctx context.Context, w *walk, s *pgServer) error {
	err := w.step(ctx, step{
		title: "the image",
		why:   "The container is made from the official image of Postgres, about 120 MB to download.",
		check: func() (string, bool) {
			if _, err := command(ctx, s.Tool, "image", "inspect", postgresImage); err != nil {
				return postgresImage + " is not here", false
			}
			return postgresImage + " is here", true
		},
		command: line(s.Tool, "pull", postgresImage),
		do:      func(ctx context.Context) error { _, err := command(ctx, s.Tool, "pull", postgresImage); return err },
	})
	if err != nil {
		return err
	}
	_, err = s.labelled(ctx)
	made := err == nil
	if errors.As(err, &advice{}) {
		return err
	}
	if !made {
		if s.Container != "" && !errors.Is(err, errNoContainer) {
			w.say("\n  %s. The pack gets a new one.", err)
		}
		if s.Port, err = freePort(); err != nil {
			return err
		}
		s.User, s.Password, s.Container = postgresUser, rand.Text(), "golings-postgres-"+strings.ToLower(rand.Text()[:12])
	}
	own, err := ownFolder()
	if err != nil {
		return err
	}
	if damaged() != "" {
		if err := folderFree(ctx); err != nil {
			return err
		}
	}
	// The value of POSTGRES_PASSWORD comes from the environment of the command, so
	// that it is not in the list of processes.
	args := []string{"run", "--detach", "--name", s.Container, "--label", packLabel, "--label", folderLabel + "=" + own,
		"--publish", address(s.Port) + ":5432",
		"--env", "POSTGRES_USER=" + s.User, "--env", "POSTGRES_PASSWORD", postgresImage}
	args = append(args, settings()...)
	first := "golings makes up a password and passes it on in the variable POSTGRES_PASSWORD."
	if made {
		args, first = []string{"start", s.Container}, ""
	}
	return w.step(ctx, step{
		title:   "the server",
		why:     "The exercises connect to it. It listens on port " + strconv.Itoa(s.Port) + ", for this computer only, and it\ndoes not start with the computer.",
		check:   func() (string, bool) { return s.status(ctx) },
		deletes: damaged(),
		first:   first,
		command: line(s.Tool, args...),
		do: func(ctx context.Context) error {
			if damaged() != "" {
				if err := folderFree(ctx); err != nil {
					return err
				}
				if err := os.RemoveAll(pgFolder()); err != nil {
					return err
				}
			}
			// Saved first: --remove has to find a container that starts and never answers.
			if err := s.save(pgFolder()); err != nil {
				return err
			}
			if _, err := commandWith(ctx, []string{"POSTGRES_PASSWORD=" + s.Password}, s.Tool, args...); err != nil {
				if made && ctx.Err() == nil { // it keeps its port, and somebody else may have that
					return advise("%w\n%s", err, startOver())
				}
				return err
			}
			return waitFor(ctx, time.Minute, func() error { return s.ours(ctx) })
		},
	})
}

// portFree reports whether nobody listens at port on this computer.
func portFree(port int) bool {
	l, err := net.Listen("tcp", address(port))
	if err != nil {
		return false
	}
	l.Close()
	return true
}

func freePort() (int, error) {
	for port := firstPort; port < firstPort+50; port++ {
		if portFree(port) {
			return port, nil
		}
	}
	return 0, fmt.Errorf("the ports %d to %d are all in use", firstPort, firstPort+49)
}

func (s pgServer) stopArgs() (program string, args []string) {
	if s.Way == "container" {
		return s.Tool, []string{"stop", s.Container}
	}
	return exe(s.Programs, "pg_ctl"), []string{"-D", filepath.ToSlash(pgData()), "-m", "fast", "-w", "stop"}
}

func (s pgServer) stopLine() string {
	program, args := s.stopArgs()
	return line(program, args...)
}

func removePostgres(ctx context.Context, w *walk) error {
	s, made := loadPostgres()
	_, missing := os.Lstat(pgFolder())
	if missing != nil && !postgresPack.on() && len(unfinished()) == 0 {
		w.say("There is nothing to remove: the pack postgres is not set up.")
		return nil
	}
	if err := notALink(ctx); err != nil {
		return err
	}
	w.say("Removing the extra pack postgres\n")

	// stop returns the command that stops our server, or nil when none runs. It
	// proves again each time that this command meets our server and nothing else.
	stop := func() ([]string, error) {
		if made && s.Way == "container" {
			_, err := s.labelled(ctx)
			if errors.Is(err, errNoContainer) {
				return nil, nil
			}
			return []string{s.Tool, "rm", "--force", "--volumes", s.Container}, err
		}
		if made && s.canStop(ctx) == nil {
			program, args := s.stopArgs()
			return append([]string{program}, args...), nil
		}
		return nil, folderFree(ctx)
	}
	stopping, err := stop()
	if err != nil && s.Way == "container" && made && !errors.As(err, &advice{}) {
		w.say("  %s.", err) // the folder is ours all the same
	} else if err != nil {
		return err
	}

	if err != nil || stopping == nil {
		w.say("This deletes the databases of the pack:")
	} else {
		w.say("This stops the server of the pack and deletes its databases:")
		w.say("  Command: %s", line(stopping[0], stopping[1:]...))
	}
	folders := unfinished()
	if missing == nil {
		folders = append(folders, pgFolder())
	}
	for _, f := range folders {
		w.say("  Delete:  %s", filepath.ToSlash(f))
	}
	if missing == nil && !made {
		w.say("  Its server.json cannot be read. If you chose a container, this shows it:")
		w.say("    docker ps --all --filter label=%s", packLabel)
	}
	w.say("It leaves these alone:")
	w.say("  - every other database, and the Postgres programs or Docker themselves")
	w.say("  - the Go driver in the module cache, because other programs may use it")
	if s.Way == "container" {
		w.say("  - the image, for the same reason. To delete it: %s", line(s.Tool, "rmi", postgresImage))
	}
	w.say("  - your code in extras/postgres/exercises and your progress in %s", filepath.ToSlash(postgresPack.state()))
	if err := w.yes(ctx, "Do this now?"); err != nil {
		return err
	}

	// Things may have changed while the question was open.
	if err := errors.Join(postgresPack.noLinks(), notALink(ctx)); err != nil {
		return err
	}
	again, now := stop()
	switch {
	case err != nil: // a container that is not ours
	case now != nil:
		return now
	case again != nil:
		if _, err := command(ctx, again[0], again[1:]...); err != nil {
			return err
		}
		if s.Way == "programs" {
			if err := folderFree(ctx); err != nil {
				return err
			}
		}
	}
	// The pack is off before its folder goes, so a stop in between leaves no pack
	// that is on without a server.
	if err := os.Remove(postgresPack.onFile()); err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, f := range folders {
		if err := os.RemoveAll(f); err != nil {
			return err
		}
	}
	// These two go only when they are empty.
	os.Remove(postgresPack.state())
	os.Remove(filepath.Dir(postgresPack.state()))
	w.say("\nDone. The pack postgres is off.")
	return nil
}
