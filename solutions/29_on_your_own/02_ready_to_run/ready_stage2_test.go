//go:build stage2

// Stage 2 of 2. A computer that wants a program to end sends it a signal, SIGTERM. In Go,
// signal.NotifyContext(ctx, syscall.SIGTERM) returns a context that ends when it comes. Without
// that, the program is gone at once, and with it the note that somebody is just sending.
// Ask for the signal before you print the first line, or it can come too early.
// On SIGTERM the program accepts no new connections and finishes the requests that run. When
// they are done, it ends at once with code 0. When they are not done after 5 seconds, it ends
// anyway, with code 1. Your http.Server can do most of it (18_http_server/06_graceful_shutdown).
// It also waits for a connection that is new and has sent nothing yet, and you can leave that so.
//
// Skipped on windows: this system cannot send SIGTERM to another program.
// Your program has to build there, and Ctrl+C shows some of it when you also give
// os.Interrupt to NotifyContext.

package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func (p *process) terminate() {
	p.t.Helper()
	if err := p.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		p.t.Fatal(err)
	}
}

// halfSent is a POST whose body has only begun.
type halfSent struct {
	net.Conn
	answers *bufio.Reader
}

// sendHalf returns when the program reads the body. It asks for the line "100 Continue",
// which net/http sends at that moment.
func sendHalf(t *testing.T, addr, first string, length int) halfSent {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	fmt.Fprintf(conn, "POST /notes HTTP/1.1\r\nHost: hut\r\nExpect: 100-continue\r\nContent-Length: %d\r\n\r\n", length)
	h := halfSent{conn, bufio.NewReader(conn)}
	for {
		line, err := h.answers.ReadString('\n')
		if err != nil {
			t.Fatalf("POST /notes: %v before the note was read", err)
		}
		if strings.TrimSpace(line) == "" {
			break
		}
	}
	fmt.Fprint(conn, first)
	return h
}

func signalled(t *testing.T) (p *process, addr string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot send SIGTERM to another program")
	}
	t.Parallel()
	data := t.TempDir()
	p = start(t, "HUT_ADDR=127.0.0.1:0", "HUT_DATA="+data)
	p.data = data
	addr = p.address()
	get(t, "http://"+addr+"/healthz") // this connection stays open, without a request
	return p, addr
}

func TestStopWithoutRequests(t *testing.T) {
	p, _ := signalled(t)
	p.terminate()
	if code := p.exitCode(3 * time.Second); code != 0 {
		t.Errorf("after SIGTERM: exit code %d, want 0 (-1 means that the signal ended the program)\nstderr: %s", code, &p.stderr)
	}
}

func TestStopFinishesTheNote(t *testing.T) {
	p, addr := signalled(t)
	note := sendHalf(t, addr, "We were ", len("We were here"))
	p.terminate()

	for began := time.Now(); ; time.Sleep(10 * time.Millisecond) {
		conn, err := net.DialTimeout("tcp", addr, time.Second)
		if err != nil {
			break
		}
		conn.Close()
		if time.Since(began) > 3*time.Second {
			t.Fatal("3 seconds after SIGTERM the program still accepts new connections")
		}
	}
	time.Sleep(300 * time.Millisecond) // the guest is slow, and the program has to wait
	fmt.Fprint(note, "here")
	res, err := http.ReadResponse(note.answers, nil)
	if err != nil {
		t.Fatalf("SIGTERM came while a note was on its way, and the guest got no answer: %v\nWant 201, and the end of the program after that\nstderr: %s", err, &p.stderr)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Errorf("the note that was on its way got status %d, want 201", res.StatusCode)
	}
	if code := p.exitCode(3 * time.Second); code != 0 {
		t.Errorf("after the last request: exit code %d, want 0\nstderr: %s", code, &p.stderr)
	}
	again := start(t, "HUT_ADDR=127.0.0.1:0", "HUT_DATA="+p.data)
	if got := get(t, "http://"+again.address()+"/notes"); got != "We were here\n" {
		t.Errorf("the guest got status 201, and after a new start the book is %q, want the note in it", got)
	}
}

func TestStopDoesNotWaitForEver(t *testing.T) {
	p, addr := signalled(t)
	sendHalf(t, addr, "We ", 1000) // the rest never comes
	began := time.Now()
	p.terminate()
	code := p.exitCode(8 * time.Second)
	if took := time.Since(began); took < 4*time.Second {
		t.Errorf("a request was running, and the program ended after %v, want it to wait 5 seconds", took.Round(time.Millisecond))
	}
	if code != 1 {
		t.Errorf("a request was not finished: exit code %d, want 1\nstderr: %s", code, &p.stderr)
	}
}
