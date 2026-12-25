// Sound: a timer of its own ends the wait, and ctx only the call.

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
	select {
	case taxi := <-o.Free:
		return &CallReply{Taxi: taxi}, nil
	case <-time.After(wait):
		return nil, status.Error(codes.DeadlineExceeded, "no taxi got free")
	case <-ctx.Done():
		return nil, status.FromContextError(ctx.Err()).Err()
	}
}
