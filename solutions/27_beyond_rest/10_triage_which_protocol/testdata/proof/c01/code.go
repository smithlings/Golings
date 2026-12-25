package c01

import (
	"net"

	parcels "github.com/smithlings/golings/solutions/27_beyond_rest/01_first_call"
	"google.golang.org/grpc"
)

func Serve(l net.Listener, desk *parcels.Desk) error {
	server := grpc.NewServer()
	parcels.RegisterParcelsServer(server, desk)
	return server.Serve(l)
}
