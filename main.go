package main

import (
	"log"
	"net"

	pb "realtime-model-monitor/api/proto"
	"realtime-model-monitor/internal/server"
	"realtime-model-monitor/internal/storage" // New import

	"google.golang.org/grpc"
)

const (
	grpcPort = ":50051"
)

func main() {
	lis, err := net.Listen("tcp", grpcPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	
	// Initialize the in-memory storage implementation
	inferenceStorage := storage.NewInMemoryStorage()

	s := grpc.NewServer()
	// Pass the storage instance to the MonitorService during initialization
	monitorService := server.NewMonitorService(inferenceStorage) // Updated call
	pb.RegisterMonitorServiceServer(s, monitorService)
	log.Printf("gRPC server listening on %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}