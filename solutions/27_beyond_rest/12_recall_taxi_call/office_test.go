package taxicall

import (
	"context"
	"net"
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
func connect(t *testing.T, office OfficeServer) OfficeClient {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	RegisterOfficeServer(server, office)
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:office",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return NewOfficeClient(conn)
}

func TestCall(t *testing.T) {
	const never = time.Hour
	for _, tt := range []struct {
		name    string
		seconds int32
		free    time.Duration // when a taxi gets free
		caller  time.Duration // how long the caller's own ctx lasts
		want    codes.Code
		after   time.Duration
	}{
		{"0 seconds, a taxi after 20 s", 0, 20 * time.Second, never, codes.OK, 20 * time.Second},
		{"0 seconds, no taxi", 0, never, never, codes.DeadlineExceeded, 30 * time.Second},
		{"5 seconds, a taxi after 4 s", 5, 4 * time.Second, never, codes.OK, 4 * time.Second},
		{"5 seconds, a taxi after 6 s", 5, 6 * time.Second, never, codes.DeadlineExceeded, 5 * time.Second},
		{"90 seconds, a taxi after 80 s", 90, 80 * time.Second, never, codes.OK, 80 * time.Second},
		{"90 seconds, but the caller leaves after 10 s", 90, never, 10 * time.Second, codes.DeadlineExceeded, 10 * time.Second},
		{"-1 seconds", -1, 20 * time.Second, never, codes.InvalidArgument, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				free := make(chan int32, 1)
				time.AfterFunc(tt.free, func() { free <- 17 })
				client := connect(t, &Office{Free: free})
				ctx, cancel := context.WithTimeout(t.Context(), tt.caller)
				defer cancel()
				start := time.Now()
				reply, err := client.Call(ctx, &CallRequest{Street: "Mill Lane 4", WaitSeconds: tt.seconds})
				if got := status.Code(err); got != tt.want {
					t.Errorf("got the code %v after %v, want %v", got, time.Since(start), tt.want)
				}
				if got := time.Since(start); got != tt.after {
					t.Errorf("the answer came after %v, want %v", got, tt.after)
				}
				if tt.want == codes.OK && reply.GetTaxi() != 17 {
					t.Errorf("got the taxi %d, want 17", reply.GetTaxi())
				}
				time.Sleep(never) // lets a Call that is still waiting return
			})
		})
	}
}

func TestCallerLeaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		free := make(chan int32, 1)
		client := connect(t, &Office{Free: free})
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		client.Call(ctx, &CallRequest{Street: "Mill Lane 4", WaitSeconds: 90})
		synctest.Wait()
		free <- 17
		synctest.Wait()
		if len(free) == 0 {
			t.Error("the caller left after 10 s, and Call still took the next taxi, for nobody")
		}
		time.Sleep(2 * time.Minute) // lets a Call that is still waiting return
	})
}
