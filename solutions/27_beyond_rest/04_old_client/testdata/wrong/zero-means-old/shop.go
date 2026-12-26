// Wrong: 0 is taken for "did not come", so nobody can order a bread that is not cut.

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
	if req.GetSliceMm() != 0 {
		sliceMm = req.GetSliceMm()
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
