package c06

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	parcels "github.com/smithlings/golings/solutions/27_beyond_rest/01_first_call"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

// hanging is a depot that never answers.
type hanging struct {
	parcels.UnimplementedParcelsServer
	stopped *time.Time
}

func (h hanging) Locate(ctx context.Context, _ *parcels.LocateRequest) (*parcels.LocateReply, error) {
	<-ctx.Done()
	*h.stopped = time.Now()
	return nil, ctx.Err()
}

func TestHangingDepot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var stopped time.Time
		listener := bufconn.Listen(1 << 20)
		server := grpc.NewServer()
		parcels.RegisterParcelsServer(server, hanging{stopped: &stopped})
		go server.Serve(listener)
		defer server.Stop()
		conn, err := grpc.NewClient("passthrough:depot",
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()

		start := time.Now()
		w := httptest.NewRecorder()
		(&Shop{parcels.NewParcelsClient(conn)}).Track().ServeHTTP(w, httptest.NewRequest("GET", "/parcels/B-204", nil))
		took := time.Since(start)
		synctest.Wait()
		if took != 2*time.Second || w.Code < http.StatusInternalServerError {
			t.Errorf("status %d after %v, want an error after 2s", w.Code, took)
		}
		if got := stopped.Sub(start); got != 2*time.Second {
			t.Errorf("the depot stopped after %v, want 2s", got)
		}
	})
}
