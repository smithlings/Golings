// Wrong: the unit is right, and the wait goes on when the caller has left.

package taxicall

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Office serves the taxi contract.
type Office struct {
	UnimplementedOfficeServer
	Free <-chan int32 // the numbers of the taxis, each when it gets free
}

// Call answers the call from the contract.
func (o *Office) Call(ctx context.Context, req *CallRequest) (*CallReply, error) {
	wait := 30 * time.Second
	switch s := req.GetWaitSeconds(); {
	case s < 0:
		return nil, status.Errorf(codes.InvalidArgument, "wait_seconds is %d", s)
	case s > 0:
		wait = time.Duration(s) * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	select {
	case taxi := <-o.Free:
		return &CallReply{Taxi: taxi}, nil
	case <-ctx.Done():
		return nil, status.FromContextError(ctx.Err()).Err()
	}
}
