// A contract changes, and the programs that were built with the old one stay in use.
// The 40 tills of the bakery were built with old/order.proto. The server is new, and
// uses order.proto.
//
// On the wire, a message is a list of numbers with values: 1: "rye", 2: 3. The number
// is the one behind the = in the .proto. Names are not sent. A program skips
// a number that it does not know, or that holds another kind of value than it expects.
// int32 and int64 are the same kind on the wire, a number and a text are not.
// A field that did not come reads as its zero value, without an error.
//
// With the word optional, a field can tell "did not come" from zero. In Go it is then a
// pointer: req.SliceMm is nil, or points to a number. A field marked deprecated works as
// before. The word asks new programs not to use it.
//
// Ask yourself: What does a till from two years ago send in a field that it does not know?
//
// Done when: Order in Shop serves old and new clients with one method.
//
//   - The reply has the product, the count, and the price of all the bread in cents.
//   - A till that shows price still shows the right one, such as "10.20" or "0.05".
//   - Every order from an old till is cut into slices of 12 mm, as it has always been.
//     A new client chooses, and 0 stays 0: the bread is not cut.
//   - The reply says how the bread was cut.
package oldclient

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Shop serves the bakery's contract.
type Shop struct {
	UnimplementedBakeryServer
	Cents map[string]int64 // the price of one bread, by product
}

// Order answers the call from the contract.
func (s *Shop) Order(ctx context.Context, req *OrderRequest) (*OrderReply, error) {
	each, ok := s.Cents[req.GetProduct()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "no bread is called %q", req.GetProduct())
	}
	sliceMm := int32(12) // an old till does not send it, and expects what it always got
	if req.SliceMm != nil {
		sliceMm = *req.SliceMm
	}
	cents := each * int64(req.GetCount())
	return &OrderReply{
		Product:    req.GetProduct(),
		Count:      req.GetCount(),
		Price:      fmt.Sprintf("%d.%02d", cents/100, cents%100), // until the last old till is gone
		PriceCents: cents,
		SliceMm:    sliceMm,
	}, nil
}
