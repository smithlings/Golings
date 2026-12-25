package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// These tests build the program once and start it as a process of its own, in an
// empty folder, as the computer of the hut would do.

const buildVersion = "v1.4.2"

var program string

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "hut")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	program = filepath.Join(tmp, "hut.exe") // Windows needs the ending, the others allow it
	out, err := exec.Command("go", "build", "-ldflags", "-X main.version="+buildVersion, "-o", program, ".").CombinedOutput()
	code := 1
	if err != nil {
		fmt.Printf("go build: %v\n%s", err, out)
	} else {
		code = m.Run()
	}
	os.RemoveAll(tmp)
	os.Exit(code)
}

// output collects what the program prints, while it runs.
type output struct {
	mu   sync.Mutex
	text bytes.Buffer
}

func (o *output) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.text.Write(p)
}

func (o *output) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.text.String()
}

type process struct {
	t              *testing.T
	cmd            *exec.Cmd
	dir            string // where it was started
	data           string // HUT_DATA, for the tests that start the program again
	stdout, stderr output
	ended          chan struct{}
}

// start starts the program with these settings and no others.
func start(t *testing.T, settings ...string) *process {
	t.Helper()
	p := &process{t: t, cmd: exec.Command(program), dir: t.TempDir(), ended: make(chan struct{})}
	p.cmd.Dir = p.dir
	p.cmd.Env = slices.DeleteFunc(os.Environ(), func(s string) bool { return strings.HasPrefix(s, "HUT_") })
	p.cmd.Env = append(p.cmd.Env, settings...)
	p.cmd.Stdout, p.cmd.Stderr = &p.stdout, &p.stderr
	if err := p.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		p.cmd.Wait() // the exit code is in ProcessState
		close(p.ended)
	}()
	t.Cleanup(func() {
		p.cmd.Process.Kill()
		<-p.ended
	})
	return p
}

// exitCode waits for the end of the program.
func (p *process) exitCode(within time.Duration) int {
	p.t.Helper()
	select {
	case <-p.ended:
		return p.cmd.ProcessState.ExitCode()
	case <-time.After(within):
		p.t.Fatalf("the program still runs after %v, want it to end\nstdout: %s\nstderr: %s", within, &p.stdout, &p.stderr)
		return 0
	}
}

// address waits for the first line on stdout and returns the address in it.
func (p *process) address() string {
	p.t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		if line, _, ok := strings.Cut(p.stdout.String(), "\n"); ok {
			addr, ok := strings.CutPrefix(strings.TrimSpace(line), "listening on http://")
			if !ok || addr == "" || strings.HasSuffix(addr, ":0") {
				p.t.Fatalf("the first line on stdout is %q, want \"listening on http://\" and the address with its real port", line)
			}
			return addr
		}
		select {
		case <-p.ended:
			p.t.Fatalf("the program ended with code %d, want it to run\nstderr: %s", p.cmd.ProcessState.ExitCode(), &p.stderr)
		case <-deadline:
			p.t.Fatalf("no line on stdout after 10 seconds, want \"listening on http://\" and the address\nstderr: %s", &p.stderr)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// client gives up when the program does not answer, so that the test can end the program.
var client = http.Client{Timeout: 10 * time.Second}

func get(t *testing.T, url string) string {
	t.Helper()
	res, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d, body %q, error %v, want 200", url, res.StatusCode, body, err)
	}
	return string(body)
}

func post(t *testing.T, url, note string) int {
	t.Helper()
	res, err := client.Post(url, "text/plain", strings.NewReader(note))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func TestRuns(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	p := start(t, "HUT_ADDR=127.0.0.1:0", "HUT_DATA="+data)
	url := "http://" + p.address()

	if got := strings.TrimSpace(get(t, url+"/healthz")); got != buildVersion {
		t.Errorf("GET /healthz returned %q, want %q, the version that this test gave to go build", got, buildVersion)
	}
	if code := post(t, url+"/notes", "What a view!"); code != http.StatusCreated {
		t.Errorf("POST /notes: status %d, want 201\nstderr: %s", code, &p.stderr)
	}
	if got := get(t, url+"/notes"); got != "What a view!\n" {
		t.Errorf("GET /notes returned %q, want the note", got)
	}
	if files, err := os.ReadDir(data); err != nil || len(files) == 0 {
		t.Errorf("HUT_DATA is empty after a note, error %v, want the book in it", err)
	}
	if files, err := os.ReadDir(p.dir); err != nil || len(files) > 0 {
		t.Errorf("the program left %v in the folder where it was started, error %v, want nothing", files, err)
	}
}

func TestBookStays(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	want := ""
	for _, note := range []string{"Rain", "Sun"} {
		p := start(t, "HUT_ADDR=127.0.0.1:0", "HUT_DATA="+data)
		url := "http://" + p.address() + "/notes"
		if got := get(t, url); got != want {
			t.Errorf("GET /notes returned %q after a new start, want %q", got, want)
		}
		if code := post(t, url, note); code != http.StatusCreated {
			t.Errorf("POST /notes: status %d, want 201\nstderr: %s", code, &p.stderr)
		}
		want += note + "\n"
		p.cmd.Process.Kill()
		<-p.ended
	}
}

func TestNoteThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	data := filepath.Join(t.TempDir(), "book")
	if err := os.Mkdir(data, 0o755); err != nil {
		t.Fatal(err)
	}
	p := start(t, "HUT_ADDR=127.0.0.1:0", "HUT_DATA="+data)
	url := "http://" + p.address() + "/notes"
	// A file takes the place of the folder, so nothing can be saved there.
	if err := errors.Join(os.RemoveAll(data), os.WriteFile(data, nil, 0o644)); err != nil {
		t.Fatal(err)
	}
	if code := post(t, url, "Lost?"); code != http.StatusInternalServerError {
		t.Errorf("POST /notes: status %d for a note that cannot be saved, want 500", code)
	}
}

// otherAddress returns another address of this computer than 127.0.0.1, or "".
func otherAddress() string {
	if runtime.GOOS == "linux" {
		return "127.0.0.2" // all of 127.0.0.0/8 is this computer there
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsGlobalUnicast() {
			return n.IP.String()
		}
	}
	return ""
}

func TestListensWhereItIsTold(t *testing.T) {
	t.Parallel()
	other := otherAddress()
	if other == "" {
		t.Skip("this computer has no other address than 127.0.0.1")
	}
	for _, tt := range []struct {
		addr      string
		reachable bool
	}{{"127.0.0.1:0", false}, {":0", true}} {
		p := start(t, "HUT_ADDR="+tt.addr, "HUT_DATA="+t.TempDir())
		_, port, err := net.SplitHostPort(p.address())
		if err != nil {
			t.Fatalf("the first line on stdout is %q, want an address with a port: %v", p.stdout.String(), err)
		}
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(other, port), 5*time.Second)
		if err == nil {
			conn.Close()
		}
		if tt.reachable && err != nil {
			t.Errorf("HUT_ADDR=%s, and the program cannot be reached at %s: %v", tt.addr, other, err)
		}
		if !tt.reachable && err == nil {
			t.Errorf("HUT_ADDR=%s, and the program can be reached at %s too, want only the address that was set", tt.addr, other)
		}
	}
}

func TestRefusesToStart(t *testing.T) {
	t.Parallel()
	data, missing := t.TempDir(), filepath.Join(t.TempDir(), "no-such-folder")
	file := filepath.Join(data, "file.txt")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	running := start(t, "HUT_ADDR=127.0.0.1:0", "HUT_DATA="+data)
	taken := running.address()
	_, err := net.Listen("tcp", taken)
	var why syscall.Errno
	if !errors.As(err, &why) {
		t.Fatalf("listening on %s, where the program listens: error %v, want the reason of the system", taken, err)
	}

	tests := []struct {
		name     string
		settings []string
		names    []string // what stderr has to name
	}{
		{"no settings", nil, []string{"HUT_ADDR", "HUT_DATA"}},
		{"both empty", []string{"HUT_ADDR=", "HUT_DATA="}, []string{"HUT_ADDR", "HUT_DATA"}},
		{"no address", []string{"HUT_DATA=" + data}, []string{"HUT_ADDR"}},
		{"no folder", []string{"HUT_ADDR=127.0.0.1:0"}, []string{"HUT_DATA"}},
		{"a folder that does not exist", []string{"HUT_ADDR=127.0.0.1:0", "HUT_DATA=" + missing}, []string{"no-such-folder"}},
		{"a file as folder", []string{"HUT_ADDR=127.0.0.1:0", "HUT_DATA=" + file}, []string{"file.txt"}},
		{"an address in use", []string{"HUT_ADDR=" + taken, "HUT_DATA=" + data}, []string{taken, why.Error()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := start(t, tt.settings...)
			if code := p.exitCode(10 * time.Second); code != 1 {
				t.Errorf("exit code %d, want 1", code)
			}
			if p.stdout.String() != "" {
				t.Errorf("stdout is %q, want nothing", p.stdout.String())
			}
			if strings.Contains(p.stderr.String(), "goroutine 1 [") {
				t.Errorf("stderr has a stack trace, want only what is wrong:\n%s", &p.stderr)
			}
			for _, name := range tt.names {
				if !strings.Contains(p.stderr.String(), name) {
					t.Errorf("stderr is %q, want it to name %s", p.stderr.String(), name)
				}
			}
		})
	}
	if _, err := os.Stat(missing); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the program made the folder %s, want it to refuse", missing)
	}
}
