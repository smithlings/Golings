// A server and its clients have to agree on what they send. In gRPC that agreement,
// the contract, is a file: parcel.proto. A tool turned it into the two .pb.go files,
// so the messages and the calls are ordinary Go types. `days_left` in the contract is
// `DaysLeft` in Go, and `GetDaysLeft()` reads it. For a contract with
// rpc Greet(GreetRequest) returns (GreetReply), the server side is a method:
//
//	func (s *Server) Greet(ctx context.Context, req *GreetRequest) (*GreetReply, error) {
//		return &GreetReply{Text: "Hello " + req.GetName()}, nil
//	}
//
// The client side was generated, and looks like a method call on this machine:
//
//	reply, err := client.Greet(ctx, &GreetRequest{Name: "Ada"})
//
// It still goes over the network, so it can fail when the method itself cannot.
//
// UnimplementedParcelsServer has every method of the contract. Each of them answers
// "Unimplemented" until your type has a method with the same name.
//
// The first check compiles the gRPC library. That can take a minute.
//
// Ask yourself: Where would you look up which fields a request has?
//
// Done when: a client can ask a Desk about its Parcels over gRPC.
//
//   - Locate answers with the city and the days left of the Place under that number.
//   - Line asks through the client and returns a line such as
//     "B-204 is in Porto, 2 days left".
//   - If the call fails, Line returns no line and an error that wraps the one it got.
//     The call ends when the ctx of Line ends.
package firstcall

import (
	"context"
	"fmt"
)

// Place is where a parcel is.
type Place struct {
	City     string
	DaysLeft int32
}

// Desk answers questions about parcels.
type Desk struct {
	UnimplementedParcelsServer
	Parcels map[string]Place // by number
}

// Locate answers the call from the contract.
func (d *Desk) Locate(ctx context.Context, req *LocateRequest) (*LocateReply, error) {
	place := d.Parcels[req.GetNumber()]
	return &LocateReply{City: place.City, DaysLeft: place.DaysLeft}, nil
}

// Line describes one parcel for the customer.
func Line(ctx context.Context, client ParcelsClient, number string) (string, error) {
	reply, err := client.Locate(ctx, &LocateRequest{Number: number})
	if err != nil {
		return "", fmt.Errorf("locate %s: %w", number, err)
	}
	return fmt.Sprintf("%s is in %s, %d days left", number, reply.GetCity(), reply.GetDaysLeft()), nil
}
