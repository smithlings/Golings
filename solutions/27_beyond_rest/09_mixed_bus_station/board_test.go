package busstation

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// patience is how long a test waits for something that should happen at once.
const patience = 2 * time.Second

// station has one line, 4, and keeps the promises of station.proto.
type station struct {
	UnimplementedStationServer
	notices []*Notice
	fresh   chan *Notice  // more notices, as they happen
	broken  chan error    // ends a stream
	fail    error         // fails every call before its first notice
	left    chan struct{} // gets a value when a client has left
	after   atomic.Int64  // what the last call asked for
}

func newStation(texts ...string) *station {
	s := &station{fresh: make(chan *Notice), broken: make(chan error), left: make(chan struct{}, 10)}
	for i, text := range texts {
		s.notices = append(s.notices, &Notice{Id: int64(i + 1), Text: text})
	}
	return s
}

func (s *station) Watch(req *WatchRequest, stream grpc.ServerStreamingServer[Notice]) error {
	s.after.Store(req.GetAfter())
	if s.fail != nil {
		return s.fail
	}
	if req.GetLine() != "4" {
		return status.Errorf(codes.NotFound, "table lines has no row %q", req.GetLine())
	}
	first := min(int(max(req.GetAfter(), 0)), len(s.notices)-1) // at least the newest one
	for _, n := range s.notices[first:] {
		if err := stream.Send(n); err != nil {
			return err
		}
	}
	for {
		select {
		case n := <-s.fresh:
			if err := stream.Send(n); err != nil {
				return err
			}
		case err := <-s.broken:
			return err
		case <-stream.Context().Done():
			s.left <- struct{}{}
			return stream.Context().Err()
		}
	}
}

// board starts the station and returns the handler in front of it.
func board(t *testing.T, s *station) http.Handler {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	RegisterStationServer(server, s)
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:station",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	mux := http.NewServeMux()
	mux.Handle("GET /lines/{line}/live", Board(NewStationClient(conn)))
	return mux
}

// serve starts the station and the web server in front of it, and returns the URL.
func serve(t *testing.T, s *station) string {
	t.Helper()
	web := httptest.NewServer(board(t, s))
	t.Cleanup(func() { web.Listener.Close(); web.CloseClientConnections() })
	return web.URL
}

// open connects a browser. The answer has started when it returns.
func open(t *testing.T, url, lastID string) (resp *http.Response, leave func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if lastID != "" {
		req.Header.Set("Last-Event-ID", lastID)
	}
	timer := time.AfterFunc(patience, cancel)
	resp, err = http.DefaultClient.Do(req)
	if !timer.Stop() || err != nil {
		t.Fatalf("Last-Event-ID %q: the browser has waited %v for the answer to start. Error: %v", lastID, patience, err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp, cancel
}

// events sends each event of an answer as one text, such as `3 {"text":"late"}`, and
// closes the channel when the answer ends.
func events(resp *http.Response) <-chan string {
	c := make(chan string, 100)
	go func() {
		defer close(c)
		var id, data string
		for lines := bufio.NewScanner(resp.Body); lines.Scan(); {
			name, value, _ := strings.Cut(lines.Text(), ":")
			value = strings.TrimPrefix(value, " ")
			switch {
			case lines.Text() == "":
				if data != "" {
					c <- id + " " + data
				}
				data = ""
			case name == "id":
				id = value
			case name == "data":
				data += value
			}
		}
	}()
	return c
}

func want(t *testing.T, c <-chan string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		select {
		case got, ok := <-c:
			if !ok {
				t.Fatalf("the answer has ended, want the event %s", text)
			}
			if got != text {
				t.Errorf("got the event %s, want %s", got, text)
			}
		case <-time.After(patience):
			t.Fatalf("waited %v for the event %s", patience, text)
		}
	}
}

func TestNotices(t *testing.T) {
	s := newStation("Bus 4 is late", "Stop moved\nto the park")
	resp, _ := open(t, serve(t, s)+"/lines/4/live", "")
	if got := resp.Header.Get("Content-Type"); resp.StatusCode != 200 || !strings.HasPrefix(got, "text/event-stream") {
		t.Errorf("the answer has the status %s and the Content-Type %q, want 200 and text/event-stream", resp.Status, got)
	}
	c := events(resp)
	want(t, c, `1 {"text":"Bus 4 is late"}`, `2 {"text":"Stop moved\nto the park"}`)
	s.fresh <- &Notice{Id: 3, Text: "Snow"}
	want(t, c, `3 {"text":"Snow"}`)
	s.fresh <- &Notice{Id: 4, Text: "No more snow"}
	want(t, c, `4 {"text":"No more snow"}`)
}

func TestFailsBeforeTheFirstNotice(t *testing.T) {
	for _, tt := range []struct {
		line string
		fail error
		want int
	}{
		{"99", nil, 404},
		{"4", status.Error(codes.Unavailable, "db-3 is restarting"), 503},
		{"4", status.Error(codes.DeadlineExceeded, "db-3 is slow"), 503},
		{"4", status.Error(codes.Internal, "db-3 is broken"), 502},
		{"4", status.Error(codes.ResourceExhausted, "db-3 is full"), 502},
		{"4", status.Error(codes.Canceled, "db-3 gave up"), 502},
		{"4", errors.New("db-3 has no table lines"), 502},
		{"4", status.Error(codes.PermissionDenied, "db-3 wants a password"), 502},
	} {
		s := newStation("Bus 4 is late")
		s.fail = tt.fail
		resp, _ := open(t, serve(t, s)+"/lines/"+tt.line+"/live", "")
		what := fmt.Sprintf("line %s, and the station fails with %v", tt.line, tt.fail)
		if tt.fail == nil {
			what = "line " + tt.line + ", which does not exist"
		}
		if resp.StatusCode != tt.want {
			t.Errorf("%s: the status is %d, want %d", what, resp.StatusCode, tt.want)
			if resp.StatusCode == 200 {
				t.Log("Watch returned before the station had answered. The header says where its error comes out")
			}
			continue
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Error(err)
		}
		if text := string(body); strings.Contains(text, "db-3") || strings.Contains(text, "table lines") {
			t.Errorf("%s: the browser can read %q, which is the station's own text", what, text)
		}
		if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
			t.Errorf("%s: the answer calls itself text/event-stream, and it is none", what)
		}
	}
}

func TestBrowserComesBack(t *testing.T) {
	for _, tt := range []struct {
		lastID string
		after  int64 // what the station has to be asked for
		missed []string
	}{
		{"1", 1, []string{`2 {"text":"two"}`, `3 {"text":"three"}`}},
		{"2", 2, []string{`3 {"text":"three"}`}},
		{"3", 3, nil},
		{"soon", 0, []string{`1 {"text":"one"}`, `2 {"text":"two"}`, `3 {"text":"three"}`}},
		{"1.5", 0, []string{`1 {"text":"one"}`, `2 {"text":"two"}`, `3 {"text":"three"}`}},
		{"2 stops", 0, []string{`1 {"text":"one"}`, `2 {"text":"two"}`, `3 {"text":"three"}`}},
		{"-1", 0, []string{`1 {"text":"one"}`, `2 {"text":"two"}`, `3 {"text":"three"}`}},
	} {
		t.Run("Last-Event-ID "+tt.lastID, func(t *testing.T) {
			s := newStation("one", "two", "three")
			resp, leave := open(t, serve(t, s)+"/lines/4/live", tt.lastID)
			c := events(resp)
			want(t, c, tt.missed...)
			if got := max(s.after.Load(), 0); got != tt.after {
				t.Errorf("the station was asked for the notices after %d, want after %d", got, tt.after)
			}
			s.fresh <- &Notice{Id: 4, Text: "four"}
			want(t, c, `4 {"text":"four"}`)
			leave()
			waitLeft(t, s)
		})
	}
}

func waitLeft(t *testing.T, s *station) {
	t.Helper()
	select {
	case <-s.left:
	case <-time.After(patience):
		t.Errorf("the browser left %v ago, and the station's stream is still open", patience)
	}
}

func TestAfterAQuietHour(t *testing.T) {
	for _, stationEnds := range []bool{true, false} {
		synctest.Test(t, func(t *testing.T) {
			s := newStation("one")
			ctx, leave := context.WithCancel(t.Context())
			defer leave()
			rec, returned := httptest.NewRecorder(), false
			h := board(t, s)
			go func() {
				h.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, "GET", "/lines/4/live", nil))
				returned = true
			}()
			time.Sleep(time.Hour) // of the test's own clock
			synctest.Wait()
			if returned {
				t.Fatal("nothing happened for an hour, and the answer has ended. Only the station or the browser may end it")
			}
			s.fresh <- &Notice{Id: 2, Text: "Snow"}
			synctest.Wait()
			if !strings.Contains(rec.Body.String(), "Snow") {
				t.Error("a notice after a quiet hour has not come")
			}
			if stationEnds {
				s.broken <- status.Error(codes.Unavailable, "db-3 is restarting")
			} else {
				leave()
			}
			synctest.Wait()
			if strings.Contains(rec.Body.String(), "db-3") {
				t.Errorf("the station's stream broke, and the browser can read its own text in %q", rec.Body)
			}
			if returned && leftBehind("09_mixed_bus_station.Board") {
				t.Error("the handler has returned, and a goroutine that it started is still running")
			}
		})
	}
}

func TestStreamEndsLater(t *testing.T) {
	for _, end := range []error{nil, status.Error(codes.Unavailable, "db-3 is restarting")} {
		s := newStation("one")
		resp, _ := open(t, serve(t, s)+"/lines/4/live", "")
		c := events(resp)
		want(t, c, `1 {"text":"one"}`)
		s.broken <- end
		select {
		case got, ok := <-c:
			if ok {
				t.Errorf("the station's stream ended with the error %v, and the browser got the event %s", end, got)
			}
		case <-time.After(patience):
			t.Errorf("the station's stream ended with the error %v, and the browser's answer is still open after %v", end, patience)
		}
	}
}

// leftBehind reports whether a goroutine of this synctest.Test still runs the function name.
func leftBehind(name string) bool {
	stacks := make([]byte, 1<<20)
	stacks = stacks[:runtime.Stack(stacks, true)]
	for one := range strings.SplitSeq(string(stacks), "\n\n") {
		if first, _, _ := strings.Cut(one, "\n"); strings.Contains(first, "synctest bubble") && strings.Contains(one, name) {
			return true
		}
	}
	return false
}
