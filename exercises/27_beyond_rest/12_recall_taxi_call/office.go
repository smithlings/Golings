// I AM NOT DONE

// A taxi office takes calls over gRPC. Whoever calls gets the next free taxi. Since last
// week the app lets people choose how many seconds they want to wait, in the field
// wait_seconds. Everybody who chooses is told that there is no taxi, although one gets
// free every few seconds. Those who leave the field empty wait and get theirs.
// An idea from an earlier chapter is wrong in this code.
//
// Done when: Call in Office answers with the number of the next taxi in Free.
//
//   - It waits as many seconds as the request says, or half a minute when it says 0. A
//     number below 0 is InvalidArgument.
//   - When no taxi gets free in that time, it gives DeadlineExceeded.
//   - It stops earlier when the caller's own time is up.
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
		wait = time.Duration(s)
	}
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	select {
	case taxi := <-o.Free:
		return &CallReply{Taxi: taxi}, nil
	case <-ctx.Done():
		return nil, status.FromContextError(ctx.Err()).Err()
	}
}
