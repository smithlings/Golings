// A Go error cannot travel. gRPC sends a code and a text, and the client builds a new
// error from them. When a server returns an ordinary error, it arrives with its whole
// text and the code Unknown, and errors.Is finds nothing in it. Two kinds have a code of
// their own: the errors of a context, and those that came from another gRPC call, which
// would go on to the client with their text. So both sides translate:
//
//	return nil, status.Error(codes.PermissionDenied, "members only") // server
//	if status.Code(err) == codes.PermissionDenied { ... }            // client
//
// The packages are google.golang.org/grpc/codes and .../status. The codes are a fixed
// list, like the status codes of HTTP. "go doc -all google.golang.org/grpc/codes"
// explains when to use which.
//
// A time limit does travel. If the client's ctx ends in 2 seconds, so does the ctx
// that the server method gets. status.FromContextError(err).Err() turns an error of a
// context into one with the fitting code.
//
// Ask yourself: What may a stranger learn from the text of an error?
//
// Done when: Book reserves a seat through an Office and its caller knows what went wrong.
//
//   - Reserve answers InvalidArgument when the seat or the guest is empty, and does
//     not call Save then. ErrNoSeat becomes NotFound, and ErrTaken AlreadyExists.
//   - An error of the context becomes DeadlineExceeded or Canceled, also when it is
//     wrapped.
//   - Every other error becomes Internal. Its text does not go to the client. It
//     goes to Log.
//   - Book returns the ticket, or an error in which errors.Is finds ErrNoSeat or
//     ErrTaken. For any other failure, it wraps the error of the call.
//   - Book gives the call 2 seconds, or less if its ctx ends sooner.
package statuscodes

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrNoSeat = errors.New("there is no such seat")
	ErrTaken  = errors.New("the seat is taken")
)

// Office sells seats.
type Office struct {
	UnimplementedBoxOfficeServer

	// Save stores a reservation and returns the number of the ticket. Its errors
	// wrap ErrNoSeat, ErrTaken, the error of ctx, or something else.
	Save func(ctx context.Context, seat, guest string) (int32, error)
	Log  func(err error)
}

// Reserve answers the call from the contract.
func (o *Office) Reserve(ctx context.Context, req *ReserveRequest) (*ReserveReply, error) {
	if req.GetSeat() == "" || req.GetGuest() == "" {
		return nil, status.Error(codes.InvalidArgument, "seat and guest are required")
	}
	ticket, err := o.Save(ctx, req.GetSeat(), req.GetGuest())
	switch {
	case err == nil:
		return &ReserveReply{Ticket: ticket}, nil
	case errors.Is(err, ErrNoSeat):
		return nil, status.Error(codes.NotFound, ErrNoSeat.Error())
	case errors.Is(err, ErrTaken):
		return nil, status.Error(codes.AlreadyExists, ErrTaken.Error())
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return nil, status.FromContextError(err).Err()
	default:
		o.Log(fmt.Errorf("reserve %s: %w", req.GetSeat(), err))
		return nil, status.Error(codes.Internal, "the seat could not be reserved")
	}
}

// Book reserves a seat and returns the number of the ticket.
func Book(ctx context.Context, client BoxOfficeClient, seat, guest string) (int32, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	reply, err := client.Reserve(ctx, &ReserveRequest{Seat: seat, Guest: guest})
	switch status.Code(err) {
	case codes.OK:
		return reply.GetTicket(), nil
	case codes.NotFound:
		return 0, fmt.Errorf("book %s: %w", seat, ErrNoSeat)
	case codes.AlreadyExists:
		return 0, fmt.Errorf("book %s: %w", seat, ErrTaken)
	default:
		return 0, fmt.Errorf("book %s: %w", seat, err)
	}
}
