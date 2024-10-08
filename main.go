package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	pb "realtime-model-monitor/api/proto"
	"realtime-model-monitor/internal/server"
)

// monitorService implements the pb.MonitorServiceServer interface.
// This struct will hold the business logic for handling monitoring requests.
type monitorService struct {
	pb.UnimplementedMonitorServiceServer
}

// LogInference handles incoming inference logging requests.
// This is a placeholder implementation that logs the request.
func (s *monitorService) LogInference(ctx context.Context, req *pb.InferenceLogRequest) (*pb.InferenceLogResponse, error) {
	log.Printf("Received inference log - ModelID: %s, InferenceID: %s, Timestamp: %d",
		req.GetModelId(), req.InferenceId, req.GetTimestamp())
	// TODO: In a real scenario, this would persist data, trigger detection, etc.
	return &pb.InferenceLogResponse{Success: true, Message: "Inference logged successfully"}, nil
}

func main() {
	// For now, read gRPC port from environment variable or use a default.
	// This will be refactored to use the internal/config package in a later commit.
	grpcPortStr := os.Getenv("GRPC_PORT")
	if grpcPortStr == "" {
		grpcPortStr = "50051" // Default gRPC port
	}
	grpcPort, err := strconv.Atoi(grpcPortStr)
	if err != nil {
		log.Fatalf("Invalid GRPC_PORT environment variable: %v", err)
	}

	// Initialize gRPC server using the new internal/server package
	grpcServer := server.NewGRPCServer(grpcPort)

	// Register our placeholder MonitorService implementation
	grpcServer.RegisterMonitorService(&monitorService{})

	// Start gRPC server in a separate goroutine
	go func() {
		if err := grpcServer.Start(); err != nil {
			log.Fatalf("Failed to start gRPC server: %v", err)
		}
	}()

	// Set up graceful shutdown for the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit // Block until a termination signal is received
	log.Println("Shutting down server...")

	grpcServer.Stop() // Gracefully stop the gRPC server
	log.Println("Server gracefully stopped.")
}
