// Sound: no run function, one loop over the names of the settings, and a goroutine that stops the server.

package main

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

var version string

func main() {
	log.SetFlags(0)
	set, missing := map[string]string{}, []string{}
	for _, name := range []string{"HUT_ADDR", "HUT_DATA"} {
		value, ok := os.LookupEnv(name)
		if !ok || value == "" {
			missing = append(missing, name)
		}
		set[name] = value
	}
	if len(missing) > 0 {
		log.Fatalf("please set %s", strings.Join(missing, " and "))
	}
	if _, err := os.ReadDir(set["HUT_DATA"]); err != nil {
		log.Fatal(err)
	}
	ln, err := net.Listen("tcp", set["HUT_ADDR"])
	if err != nil {
		log.Fatal(err)
	}

	b := &book{path: filepath.Join(set["HUT_DATA"], "guests.log")}
	srv := &http.Server{ReadHeaderTimeout: 3 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /healthz":
			io.WriteString(w, version)
		case "GET /notes":
			b.read(w, r)
		case "POST /notes":
			b.add(w, r)
		default:
			http.NotFound(w, r)
		}
	})}

	signals, stopped := make(chan os.Signal, 1), make(chan error)
	signal.Notify(signals, syscall.SIGTERM)
	go func() {
		<-signals
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		stopped <- srv.Shutdown(ctx)
	}()
	os.Stdout.WriteString("listening on http://" + ln.Addr().String() + "\n")
	if err := srv.Serve(ln); err != http.ErrServerClosed {
		log.Fatal(err)
	}
	if err := <-stopped; err != nil {
		log.Fatal("gave up waiting: ", err)
	}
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
