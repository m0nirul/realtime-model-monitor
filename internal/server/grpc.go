package server

import (
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "realtime-model-monitor/api/proto"
)

// GRPCServer represents our gRPC server instance.
type GRPCServer struct {
	server *grpc.Server
	port   int
}

// NewGRPCServer creates a new GRPCServer instance configured with a port.
// It also enables gRPC reflection for development tools.
func NewGRPCServer(port int) *GRPCServer {
	s := grpc.NewServer()
	reflection.Register(s) // Enable gRPC reflection for development/debugging tools

	return &GRPCServer{
		server: s,
		port:   port,
	}
}

// Start listens on the configured port and begins serving gRPC requests.
func (gs *GRPCServer) Start() error {
	addr := fmt.Sprintf(":%d", gs.port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	log.Printf("gRPC server listening on %s", addr)
	return gs.server.Serve(lis)
}

// Stop gracefully stops the gRPC server.
func (gs *GRPCServer) Stop() {
	gs.server.GracefulStop()
	log.Println("gRPC server stopped gracefully")
}

// RegisterMonitorService registers a concrete implementation of the MonitorServiceServer
// interface with the gRPC server.
func (gs *GRPCServer) RegisterMonitorService(impl pb.MonitorServiceServer) {
	pb.RegisterMonitorServiceServer(gs.server, impl)
}
