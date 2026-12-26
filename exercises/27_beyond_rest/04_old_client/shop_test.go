package oldclient

import (
	"context"
	"net"
	"testing"

	"github.com/smithlings/golings/exercises/27_beyond_rest/04_old_client/careless"
	"github.com/smithlings/golings/exercises/27_beyond_rest/04_old_client/old"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"
)

// connect starts the new server in memory. It returns a new client, and an old one that
// was generated from old/order.proto.
func connect(t *testing.T) (BakeryClient, old.BakeryClient) {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	shop := &Shop{Cents: map[string]int64{"rye": 340, "roll": 5}}
	RegisterBakeryServer(server, shop)

	// A real contract keeps its package name, here bakery.v1, when it changes. One Go
	// program cannot hold both versions under one name, so old/order.proto has another
	// one, and the server answers to both. The messages do not contain that name.
	desc := Bakery_ServiceDesc
	desc.ServiceName = old.Bakery_ServiceDesc.ServiceName
	server.RegisterService(&desc, shop)

	go server.Serve(listener)
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:shop",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return NewBakeryClient(conn), old.NewBakeryClient(conn)
}

func TestOldTill(t *testing.T) {
	client, till := connect(t)
	for _, tt := range []struct {
		bread string
		count int32
		price string
	}{
		{"rye", 3, "10.20"},
		{"rye", 1, "3.40"},
		{"roll", 1, "0.05"},
		{"roll", 20, "1.00"},
	} {
		reply, err := till.Order(t.Context(), &old.OrderRequest{Bread: tt.bread, Count: tt.count})
		if err != nil {
			t.Fatalf("an old till orders %d %s: %v", tt.count, tt.bread, err)
		}
		if reply.GetBread() != tt.bread || reply.GetCount() != tt.count {
			t.Errorf("an old till orders %d %s and reads %d %s", tt.count, tt.bread, reply.GetCount(), reply.GetBread())
		}
		if reply.GetPrice() != tt.price {
			t.Errorf("an old till orders %d %s and shows the price %q, want %q", tt.count, tt.bread, reply.GetPrice(), tt.price)
		}

		// The till cannot read how the bread was cut. A new client that sends the same
		// request can.
		cut, err := client.Order(t.Context(), &OrderRequest{Product: tt.bread, Count: tt.count})
		if err != nil {
			t.Fatal(err)
		}
		if cut.GetSliceMm() != 12 {
			t.Errorf("an order that says nothing about slices is cut to %d mm, want 12", cut.GetSliceMm())
		}
	}
}

func TestNewClient(t *testing.T) {
	client, _ := connect(t)
	for _, mm := range []int32{0, 8, 12, 20} {
		reply, err := client.Order(t.Context(), &OrderRequest{Product: "rye", Count: 3, SliceMm: new(mm)})
		if err != nil {
			t.Fatal(err)
		}
		if reply.GetProduct() != "rye" || reply.GetCount() != 3 || reply.GetPriceCents() != 1020 {
			t.Errorf("a new client orders 3 rye for 1020 cents and gets %v", reply)
		}
		if reply.GetSliceMm() != mm {
			t.Errorf("a new client orders slices of %d mm and gets %d mm", mm, reply.GetSliceMm())
		}
	}
}

// TestCarelessContract does not use your code. It shows what an old till would have read
// if the careless contract had been used.
func TestCarelessContract(t *testing.T) {
	sent := &careless.OrderReply{Product: "rye", Count: 3, Price: 1020, Allergens: "nuts", Shop: "Harbour"}
	wire, err := proto.Marshal(sent)
	if err != nil {
		t.Fatal(err)
	}
	var till old.OrderReply
	if err := proto.Unmarshal(wire, &till); err != nil {
		t.Fatalf("the till cannot read the reply: %v", err)
	}
	want := &old.OrderReply{Bread: "rye", Count: 3, Price: "", Note: "nuts"}
	if till.GetBread() != want.Bread || till.GetCount() != want.Count || till.GetPrice() != want.Price || till.GetNote() != want.Note {
		t.Errorf("the till reads %v, want %v", &till, want)
	}
}
