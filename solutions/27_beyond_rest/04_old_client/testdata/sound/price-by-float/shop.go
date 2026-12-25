// Sound: the price is printed from a float64, which is exact enough for two digits.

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
		Price:      fmt.Sprintf("%.2f", float64(cents)/100), // until the last old till is gone
		PriceCents: cents,
		SliceMm:    sliceMm,
	}, nil
}
