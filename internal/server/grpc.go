package server

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"google.golang.org/grpc"

	pb "realtime-model-monitor/api/proto"
	"realtime-model-monitor/internal/storage"
)

// MonitorService implements the gRPC server interface for model monitoring.
type MonitorService struct {
	pb.UnimplementedMonitorServiceServer
	storage storage.Storage
}

// NewMonitorService creates a new MonitorService instance.
func NewMonitorService(s storage.Storage) *MonitorService {
	return &MonitorService{
		storage: s,
	}
}

// LogInference implements pb.MonitorServiceServer.
func (s *MonitorService) LogInference(ctx context.Context, req *pb.LogInferenceRequest) (*pb.LogInferenceResponse, error) {
	log.Printf("Received inference log for model: %s", req.ModelId)
	// TODO: Implement actual storage logic, error handling, etc.
	return &pb.LogInferenceResponse{Success: true, Message: "Inference logged successfully"}, nil
}

// GRPCServer wraps the gRPC server and provides graceful shutdown capabilities.
type GRPCServer struct {
	grpcServer *grpc.Server
	listener   net.Listener
	wg         sync.WaitGroup // To wait for the server to fully stop
	port       string
}

// NewGRPCServer creates a new GRPCServer instance, setting up the listener and registering services.
func NewGRPCServer(port string, storage storage.Storage) (*GRPCServer, error) {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return nil, fmt.Errorf("failed to listen on port %s: %w", port, err)
	}

	s := grpc.NewServer()
	monitorService := NewMonitorService(storage)
	pb.RegisterMonitorServiceServer(s, monitorService)

	return &GRPCServer{
		grpcServer: s,
		listener:   lis,
		port:       port,
	},
	nil
}

// Start runs the gRPC server in a blocking manner. It should typically be called in a goroutine.
// It will block until the server is stopped (e.g., by calling Stop or via an error).
func (s *GRPCServer) Start() {
	s.wg.Add(1)
	defer s.wg.Done()

	log.Printf("gRPC server listening on port %s", s.port)
	if err := s.grpcServer.Serve(s.listener); err != nil && err != grpc.ErrServerStopped {
		log.Printf("gRPC server failed to serve: %v", err)
	}
	log.Printf("gRPC server stopped serving on port %s", s.port)
}

// Stop gracefully shuts down the gRPC server.
// It waits for ongoing RPCs to complete within the provided context's timeout.
func (s *GRPCServer) Stop(ctx context.Context) {
	log.Println("Initiating gRPC server shutdown...")

	stopped := make(chan struct{})
	go func() {
		s.grpcServer.GracefulStop() // Blocks until all RPCs are finished or timeout
		close(stopped)
	}()

	select {
	case <-ctx.Done():
		log.Printf("gRPC server graceful shutdown timed out after %s, forcing stop...", ctx.Err().Error())
		s.grpcServer.Stop() // Forcefully stop
	case <-stopped:
		log.Println("gRPC server gracefully stopped.")
	}

	// Wait for the Start goroutine to finish (ensures Serve has exited cleanly)
	s.wg.Wait()
	log.Println("gRPC server shutdown complete.")
}

// GetPort returns the port the server is listening on.
func (s *GRPCServer) GetPort() string {
	return s.port
}
