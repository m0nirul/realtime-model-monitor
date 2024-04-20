package main

import (
	"log"

	"realtime-model-monitor/internal/config"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	log.Printf("Starting Real-time Model Monitor with configuration: %+v", cfg)

	// TODO: Initialize gRPC server
	// TODO: Initialize HTTP server
	// TODO: Initialize data stores
	// TODO: Start drift detection and XAI modules

	// Keep the main goroutine alive for now
	select {}
}
