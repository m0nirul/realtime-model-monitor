package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"realtime-model-monitor/internal/config"
	"realtime-model-monitor/internal/server"
	"realtime-model-monitor/internal/storage"
	"realtime-model-monitor/internal/storage/inmemory"
)

const shutdownTimeout = 10 * time.Second // Maximum time to wait for graceful shutdown

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize storage based on configuration
	var s storage.Storage
	switch cfg.StorageType {
	case "inmemory":
		s = inmemory.NewInMemoryStorage()
	default:
		log.Fatalf("Unsupported storage type: %s", cfg.StorageType)
	}

	// Create a root context that can be cancelled to signal overall application shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // Ensure cancel is called eventually

	// Set up signal handling to listen for OS interrupt and termination signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Create and initialize the gRPC server
	grpcServer, err := server.NewGRPCServer(cfg.GRPCPort, s)
	if err != nil {
		log.Fatalf("Failed to create gRPC server: %v", err)
	}

	// Start the gRPC server in a goroutine so main can listen for signals
	go grpcServer.Start()

	// Block main goroutine until a shutdown signal is received or the root context is cancelled
	select {
	case sig := <-sigChan:
		log.Printf("Received OS signal '%s'. Initiating graceful shutdown...", sig)
	case <-ctx.Done():
		log.Println("Application context cancelled. Initiating graceful shutdown...")
	}

	// Create a context with a timeout for the server shutdown process
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer shutdownCancel()

	// Call the server's Stop method to perform a graceful shutdown
	grpcServer.Stop(shutdownCtx)

	log.Println("Application shut down gracefully.")
}