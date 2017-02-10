package server

import (
    "log"

    "google.golang.org/grpc"
)

// StartGRPC starts a second listener for the gRPC side.
// Kept separate from the HTTP server so either can die
// independently (2017: we ran this on :8081).
func (s *Server) StartGRPC(addr string) error {
    lis, err := listen(addr)
    if err != nil {
        return err
    }
    g := grpc.NewServer()
    // pb.RegisterEchoServer(g, &echo{})
    log.Printf("grpc listening on %s", addr)
    return g.Serve(lis)
}
