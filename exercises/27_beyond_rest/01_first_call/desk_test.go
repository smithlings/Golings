package firstcall

import (
	"context"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// connect starts a gRPC server for desk and returns a client for it. bufconn is a
// connection in memory, so nothing goes over the network.
func connect(t *testing.T, desk ParcelsServer) ParcelsClient {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	RegisterParcelsServer(server, desk)
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:desk",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials())) // no TLS inside one program
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return NewParcelsClient(conn)
}

var parcels = map[string]Place{
	"B-204": {"Porto", 2},
	"K-9":   {"Oslo", 14},
}

func TestLocate(t *testing.T) {
	client := connect(t, &Desk{Parcels: parcels})
	for number, want := range parcels {
		reply, err := client.Locate(t.Context(), &LocateRequest{Number: number})
		if status.Code(err) == codes.Unimplemented {
			t.Fatalf("the server says that it has no method Locate: %v", err)
		}
		if err != nil {
			t.Fatalf("Locate(%s) failed: %v", number, err)
		}
		if got := (Place{reply.GetCity(), reply.GetDaysLeft()}); got != want {
			t.Errorf("Locate(%s) answered %+v, want %+v", number, got, want)
		}
	}
}

func TestLine(t *testing.T) {
	client := connect(t, &Desk{Parcels: parcels})
	for number, want := range map[string]string{
		"B-204": "B-204 is in Porto, 2 days left",
		"K-9":   "K-9 is in Oslo, 14 days left",
	} {
		if got, err := Line(t.Context(), client, number); got != want || err != nil {
			t.Errorf("Line(%s) = %q, %v, want %q and no error", number, got, err, want)
		}
	}
}

func TestLineAfterItsTimeIsUp(t *testing.T) {
	client := connect(t, &Desk{Parcels: parcels})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got, err := Line(ctx, client, "B-204"); status.Code(err) != codes.Canceled {
		t.Errorf("the ctx of Line has ended, and Line returned %q, %v, want an error with the code Canceled", got, err)
	}
}

func TestLineWhenTheCallFails(t *testing.T) {
	client := connect(t, UnimplementedParcelsServer{}) // a server that can do nothing yet
	got, err := Line(t.Context(), client, "B-204")
	if err == nil {
		t.Fatalf("the call failed, and Line returned %q and no error", got)
	}
	if got != "" {
		t.Errorf("the call failed, and Line returned the line %q with its error", got)
	}
	if status.Code(err) != codes.Unimplemented {
		t.Errorf("Line returned the error %q, want one that wraps the error of the call", err)
	}
}
