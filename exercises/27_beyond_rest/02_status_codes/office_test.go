package statuscodes

import (
	"context"
	"errors"
	"fmt"
	"net"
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
func connect(t *testing.T, office BoxOfficeServer) BoxOfficeClient {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	RegisterBoxOfficeServer(server, office)
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:office",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return NewBoxOfficeClient(conn)
}

// failing is an Office whose Save returns err. The errors it logs end up in logged.
func failing(err error, logged *[]error) *Office {
	return &Office{
		Save: func(context.Context, string, string) (int32, error) { return 0, err },
		Log:  func(err error) { *logged = append(*logged, err) },
	}
}

func TestBook(t *testing.T) {
	var got string
	client := connect(t, &Office{
		Save: func(_ context.Context, seat, guest string) (int32, error) {
			got = guest + " in " + seat
			return 71, nil
		},
		Log: func(err error) { t.Errorf("logged %q, and nothing went wrong", err) },
	})
	ticket, err := Book(t.Context(), client, "C12", "Ada")
	if ticket != 71 || err != nil {
		t.Errorf("Book = %d, %v, want the ticket 71 and no error", ticket, err)
	}
	if got != "Ada in C12" {
		t.Errorf("Save got %q, want Ada in C12", got)
	}
}

func TestCodes(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{fmt.Errorf("seat Z99: %w", ErrNoSeat), codes.NotFound},
		{fmt.Errorf("seat C12: %w", ErrTaken), codes.AlreadyExists},
		{fmt.Errorf("save: %w", context.DeadlineExceeded), codes.DeadlineExceeded},
		{fmt.Errorf("save: %w", context.Canceled), codes.Canceled},
		{errors.New("open /srv/theatre/seats.db: disk full"), codes.Internal},
		// Save asked another gRPC server, and that one refused.
		{fmt.Errorf("audit: %w", status.Error(codes.PermissionDenied, "no key in /srv/theatre")), codes.Internal},
	} {
		var logged []error
		client := connect(t, failing(tt.err, &logged))
		_, err := client.Reserve(t.Context(), &ReserveRequest{Seat: "C12", Guest: "Ada"})
		if got := status.Code(err); got != tt.want {
			t.Errorf("Save failed with %q, and the client got the code %v, want %v", tt.err, got, tt.want)
		}
		if tt.want != codes.Internal {
			continue
		}
		if err != nil && strings.Contains(err.Error(), "/srv/theatre") {
			t.Errorf("the client can read %q, which is nothing for strangers", err)
		}
		if len(logged) != 1 || !errors.Is(logged[0], tt.err) {
			t.Errorf("Save failed with %q, and Log got %q, want that error once", tt.err, logged)
		}
	}
}

func TestEmptyFields(t *testing.T) {
	saves := 0
	client := connect(t, &Office{
		Save: func(context.Context, string, string) (int32, error) { saves++; return 1, nil },
		Log:  func(error) {},
	})
	for _, req := range []*ReserveRequest{{Guest: "Ada"}, {Seat: "C12"}, {}} {
		_, err := client.Reserve(t.Context(), req)
		if got := status.Code(err); got != codes.InvalidArgument {
			t.Errorf("Reserve for seat %q and guest %q: code %v, want InvalidArgument", req.GetSeat(), req.GetGuest(), got)
		}
	}
	if saves > 0 {
		t.Errorf("Save was called %d times without a seat or a guest, want 0", saves)
	}
}

func TestBookTellsWhy(t *testing.T) {
	all := []error{ErrNoSeat, ErrTaken}
	for _, tt := range []struct {
		err, want error
		code      codes.Code // when want is nil
	}{
		{fmt.Errorf("seat Z99: %w", ErrNoSeat), ErrNoSeat, 0},
		{fmt.Errorf("seat C12: %w", ErrTaken), ErrTaken, 0},
		{errors.New("disk full"), nil, codes.Internal},
	} {
		var logged []error
		_, err := Book(t.Context(), connect(t, failing(tt.err, &logged)), "C12", "Ada")
		if err == nil {
			t.Errorf("Save failed with %q, and Book returned no error", tt.err)
			continue
		}
		for _, e := range all {
			if got, want := errors.Is(err, e), e == tt.want; got != want {
				t.Errorf("Save failed with %q, and Book returned %q: errors.Is(err, %q) = %v, want %v", tt.err, err, e, got, want)
			}
		}
		if tt.want == nil && status.Code(err) != tt.code {
			t.Errorf("Save failed with %q, and Book returned %q, want an error that wraps the one with the code %v", tt.err, err, tt.code)
		}
	}
}

// hanging is a server without a limit of its own.
type hanging struct{ UnimplementedBoxOfficeServer }

func (hanging) Reserve(ctx context.Context, _ *ReserveRequest) (*ReserveReply, error) {
	<-ctx.Done()
	return nil, status.FromContextError(ctx.Err()).Err()
}

func TestBookSetsTheLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
		defer cancel()
		start := time.Now()
		_, err := Book(ctx, connect(t, hanging{}), "C12", "Ada")
		if took := time.Since(start); took != 2*time.Second || err == nil {
			t.Errorf("the server hangs, and Book returned %v after %v, want an error after 2s", err, took)
		}
	})
}

func TestTimeLimit(t *testing.T) {
	for _, tt := range []struct{ caller, want time.Duration }{
		{time.Hour, 2 * time.Second},
		{500 * time.Millisecond, 500 * time.Millisecond},
	} {
		synctest.Test(t, func(t *testing.T) {
			var saveEnded time.Duration
			start := time.Now()
			client := connect(t, &Office{
				Save: func(ctx context.Context, _, _ string) (int32, error) { // hangs until ctx ends
					<-ctx.Done()
					saveEnded = time.Since(start)
					return 0, ctx.Err()
				},
				Log: func(error) {},
			})
			ctx, cancel := context.WithTimeout(t.Context(), tt.caller)
			defer cancel()
			_, err := Book(ctx, client, "C12", "Ada")
			took := time.Since(start)
			synctest.Wait()
			if took != tt.want {
				t.Errorf("Save hangs and the caller of Book has %v: Book returned after %v, want %v", tt.caller, took, tt.want)
			}
			if saveEnded != tt.want {
				t.Errorf("the ctx of Save ended after %v, want %v", saveEnded, tt.want)
			}
			if status.Code(err) != codes.DeadlineExceeded {
				t.Errorf("Book returned %v, want an error that wraps the one with the code DeadlineExceeded", err)
			}
		})
	}
}
