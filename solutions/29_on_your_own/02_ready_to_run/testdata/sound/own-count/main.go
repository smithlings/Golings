// Sound: closes the listener and counts the running requests itself, without Shutdown.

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
	var running sync.WaitGroup
	counted := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		running.Add(1)
		defer running.Done()
		w.Header().Set("Connection", "close")
		mux.ServeHTTP(w, r)
		http.NewResponseController(w).Flush()
	})
	srv := &http.Server{Handler: counted, ReadHeaderTimeout: 5 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(ln) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	// ctx has ended, so the wait needs a context of its own. run returns only after
	// Shutdown does, because the end of main cuts off every request.
	ln.Close()
	done := make(chan struct{})
	go func() { running.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-time.After(patience):
		return errors.New("some requests did not finish")
	}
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
