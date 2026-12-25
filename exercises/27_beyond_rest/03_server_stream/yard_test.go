package serverstream

import (
	"context"
	"errors"
	"io"
	"net"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// connect starts a gRPC server in memory and returns a client for it.
func connect(t *testing.T, depot DepotServer) DepotClient {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	RegisterDepotServer(server, depot)
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:depot",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return NewDepotClient(conn)
}

// yard has one tram, whose arrivals come from a channel.
func yard(arrivals <-chan string, stopped *bool) *Yard {
	return &Yard{Subscribe: func(line string) (<-chan string, func()) {
		if line != "7" {
			panic("Subscribe got the line " + line + ", want 7")
		}
		return arrivals, func() { *stopped = true }
	}}
}

// trip returns a channel that already holds these stops.
func trip(stops ...string) chan string {
	c := make(chan string, 100)
	for _, s := range stops {
		c <- s
	}
	return c
}

// bubble is synctest.Test, and stops the tests when a loop goes round without a rest.
// Inside, no time passes while a goroutine is busy, so the limit is on the real clock.
func bubble(t *testing.T, f func(t *testing.T)) {
	t.Helper()
	const limit = 10 * time.Second
	busy := time.AfterFunc(limit, func() {
		panic("a loop is still busy after " + limit.String() + ", so the tests stop. What in it never has to wait?")
	})
	defer busy.Stop()
	synctest.Test(t, f)
}

func TestRide(t *testing.T) {
	for _, tt := range []struct {
		name string
		last string
		ends bool // the trip ends after the last arrival
		want []string
	}{
		{"gets off on the way", "Market", false, []string{"Depot", "Market"}},
		{"gets off at the first stop", "Depot", false, []string{"Depot"}},
		{"stays until the end of the trip", "Airport", true, []string{"Depot", "Market", "Harbour"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			bubble(t, func(t *testing.T) {
				arrivals, stopped := trip("Depot", "Market", "Harbour"), false
				if tt.ends {
					close(arrivals)
				}
				ctx, cancel := context.WithTimeout(t.Context(), time.Hour) // of the test's own clock
				defer cancel()
				got, err := Ride(ctx, connect(t, yard(arrivals, &stopped)), "7", tt.last)
				if err != nil || !slices.Equal(got, tt.want) {
					t.Errorf("Ride to %s = %q, %v, want %q and no error", tt.last, got, err, tt.want)
				}
				synctest.Wait()
				if !stopped {
					t.Errorf("Ride to %s has returned, and Watch is still running on the server", tt.last)
				}
				if !tt.ends {
					close(arrivals) // lets a Watch that hangs return
				}
			})
		})
	}
}

func TestArrivalsComeAtOnce(t *testing.T) {
	bubble(t, func(t *testing.T) {
		arrivals, stopped := make(chan string), false
		go func() {
			defer close(arrivals)
			for _, s := range []string{"Depot", "Market", "Harbour"} {
				time.Sleep(time.Minute)
				arrivals <- s
			}
		}()
		start := time.Now()
		stream, err := connect(t, yard(arrivals, &stopped)).Watch(t.Context(), &WatchRequest{Line: "7"})
		if err != nil {
			t.Fatal(err)
		}
		for i, want := range []string{"Depot", "Market", "Harbour"} {
			arrival, err := stream.Recv()
			if err != nil {
				t.Fatalf("waiting for %s: %v", want, err)
			}
			due := time.Duration(i+1) * time.Minute
			if got := time.Since(start); arrival.GetStop() != want || got != due {
				t.Errorf("message %d is %s after %v, want %s after %v", i+1, arrival.GetStop(), got, want, due)
			}
		}
		if _, err := stream.Recv(); !errors.Is(err, io.EOF) {
			t.Errorf("after the end of the trip Recv returned %v, want io.EOF", err)
		}
	})
}

func TestClientLeaves(t *testing.T) {
	bubble(t, func(t *testing.T) {
		arrivals, stopped := make(chan string), false
		ctx, leave := context.WithCancel(t.Context())
		defer leave()
		if _, err := connect(t, yard(arrivals, &stopped)).Watch(ctx, &WatchRequest{Line: "7"}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if stopped {
			t.Error("Watch returned while the client was waiting for the first tram")
		}
		leave()
		synctest.Wait()
		if !stopped {
			t.Error("the client has left, no tram moves, and Watch is still running")
		}
		if stopped && leftBehind(".(*Yard).") {
			t.Error("Watch has returned, and a goroutine that it started is still running")
		}
		close(arrivals) // lets a Watch that hangs return
	})
}

func TestCallerOfRideLeaves(t *testing.T) {
	bubble(t, func(t *testing.T) {
		arrivals, stopped := trip("Depot"), false
		time.AfterFunc(time.Hour, func() { close(arrivals) }) // lets a Ride that hangs return
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		start := time.Now()
		got, err := Ride(ctx, connect(t, yard(arrivals, &stopped)), "7", "Harbour")
		if took := time.Since(start); took != time.Minute {
			t.Errorf("the ctx of Ride ended after 1m0s, and Ride returned after %v", took)
		}
		if status.Code(err) != codes.DeadlineExceeded && !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("the ctx of Ride ended before the trip did, and Ride returned %q, %v, want an error with the code DeadlineExceeded", got, err)
		}
		time.Sleep(time.Hour)
	})
}

// broken sends one arrival and fails.
type broken struct{ UnimplementedDepotServer }

func (broken) Watch(_ *WatchRequest, stream grpc.ServerStreamingServer[Arrival]) error {
	stream.Send(&Arrival{Stop: "Depot"})
	return status.Error(codes.Unavailable, "power cut")
}

func TestStreamBreaks(t *testing.T) {
	_, err := Ride(t.Context(), connect(t, broken{}), "7", "Harbour")
	if status.Code(err) != codes.Unavailable {
		t.Errorf("the stream broke with Unavailable, and Ride returned the error %v, want one that wraps it", err)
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
