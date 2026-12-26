// A mountain hut keeps its guest book in this small server. POST /notes adds the
// body to the book, and GET /notes returns the book. That part works, on your
// laptop. Soon it runs on a computer that you have never seen, started by a
// program and not by you. Then it has to be told where things are, say clearly
// what is missing, and tell which version it is.
//
// Settings come from the environment, a list of names and values that a program
// gets from whoever starts it. os.Getenv("HUT_ADDR") reads one of them and returns
// "" when it is missing. To try it in a terminal such as bash:
//
//	mkdir -p /tmp/hut
//	HUT_ADDR=localhost:8080 HUT_DATA=/tmp/hut go run ./exercises/29_on_your_own/02_ready_to_run
//
// The version comes from the build. This command puts v1.4.2 into the package
// variable named version, which must be a string and a var, not a const:
//
//	go build -ldflags "-X main.version=v1.4.2"
//
// The exercise has two stages. Stage 2 is about the end of the program.
//
// Ask yourself: What does somebody see who starts it and forgot a setting?
//
// Done when:
//
//   - HUT_ADDR is the address to listen on, that one and no other. With :8080,
//     which names only a port, other computers can reach the program too.
//   - HUT_DATA is the folder with the book. The program writes nowhere else,
//     wherever it is started, and the book is still there after a new start.
//   - If settings are missing or empty, it names every one of them on stderr.
//     Whether the others are right can wait for the next start.
//   - If HUT_DATA is not a folder that exists, it names that folder on stderr
//     and does not make one.
//   - If it cannot listen on HUT_ADDR, stderr has the address and the reason that
//     net.Listen gives.
//   - In these three cases it prints nothing on stdout, and no stack trace, and
//     exits with code 1.
//   - Otherwise its first line on stdout is "listening on http://" and the
//     address with the port it really has. HUT_ADDR=127.0.0.1:0 asks the system
//     for a free port.
//     net.Listen opens the port and returns a listener that knows its address,
//     and srv.Serve takes that listener.
//   - GET /healthz answers 200, and its text is the version from the build.
//   - A note that cannot be saved still gets the status 500, never 201.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

// version is filled in by go build -ldflags "-X main.version=...".
var version = "dev"

// patience is how long running requests may take once the program has to end.
const patience = 5 * time.Second

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	// First of all, so that no signal can come too early.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	s, err := readSettings()
	if err != nil {
		return err
	}
	b := &book{path: filepath.Join(s.data, "book.txt")}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", b.read)
	mux.HandleFunc("POST /notes", b.add)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, version)
	})

	// Listening and serving are two steps, because the port is known in between.
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	fmt.Printf("listening on http://%s\n", ln.Addr())
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(ln) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	// ctx has ended, so the wait needs a context of its own. run returns only after
	// Shutdown does, because the end of main cuts off every request.
	wait, cancel := context.WithTimeout(context.Background(), patience)
	defer cancel()
	if err := srv.Shutdown(wait); err != nil {
		return fmt.Errorf("some requests did not finish in %v: %w", patience, err)
	}
	return nil
}

// settings are what whoever starts the program has to say.
type settings struct {
	addr, data string
}

func readSettings() (settings, error) {
	s := settings{addr: os.Getenv("HUT_ADDR"), data: os.Getenv("HUT_DATA")}
	var problems []error
	if s.addr == "" {
		problems = append(problems, errors.New("HUT_ADDR is not set. It is the address to listen on, such as localhost:8080"))
	}
	if s.data == "" {
		problems = append(problems, errors.New("HUT_DATA is not set. It is the folder with the book"))
	} else if info, err := os.Stat(s.data); err != nil {
		problems = append(problems, fmt.Errorf("HUT_DATA: %w", err))
	} else if !info.IsDir() {
		problems = append(problems, fmt.Errorf("HUT_DATA: %s is not a folder", s.data))
	}
	return s, errors.Join(problems...)
}

// book is the guest book, a file with one note per line. This part is finished.
type book struct {
	mu   sync.Mutex
	path string
}

func (b *book) read(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	data, err := os.ReadFile(b.path)
	b.mu.Unlock()
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Print(err)
		http.Error(w, "the book cannot be read", http.StatusInternalServerError)
		return
	}
	w.Write(data)
}

func (b *book) add(w http.ResponseWriter, r *http.Request) {
	note, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if err != nil {
		http.Error(w, "the note did not arrive, or it is too long", http.StatusBadRequest)
		return
	}
	if err := b.save(note); err != nil {
		log.Print(err)
		http.Error(w, "the note was not saved", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (b *book) save(note []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	f, err := os.OpenFile(b.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(note, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
