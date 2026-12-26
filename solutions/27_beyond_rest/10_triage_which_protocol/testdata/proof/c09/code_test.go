package c09

import (
	"context"
	"net"
	"testing"

	bakery "github.com/smithlings/golings/solutions/27_beyond_rest/04_old_client"
	"github.com/smithlings/golings/solutions/27_beyond_rest/04_old_client/old"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

// server is an old one. It fills price and has never heard of price_cents.
type server struct{ old.UnimplementedBakeryServer }

func (server) Order(_ context.Context, req *old.OrderRequest) (*old.OrderReply, error) {
	return &old.OrderReply{Bread: req.GetBread(), Count: req.GetCount(), Price: "10.20"}, nil
}

func TestOldServerGivesBreadAway(t *testing.T) {
	listener := bufconn.Listen(1 << 20)
	s := grpc.NewServer()
	// One program cannot hold two contracts with one name, so the old one has another.
	desc := old.Bakery_ServiceDesc
	desc.ServiceName = bakery.Bakery_ServiceDesc.ServiceName
	s.RegisterService(&desc, server{})
	go s.Serve(listener)
	defer s.Stop()
	conn, err := grpc.NewClient("passthrough:bakery",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	got, err := PriceLine(t.Context(), bakery.NewBakeryClient(conn), "rye", 3)
	if got != "Free today!" || err != nil {
		t.Errorf("the till shows %q, %v, want the bug: Free today!", got, err)
	}
}
