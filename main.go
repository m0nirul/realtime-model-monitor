package main

import (
	"log"
	"realtime-model-monitor/internal/config"
)

func main() {
	log.Println("Starting realtime-model-monitor...")

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	log.Printf("Configuration loaded: %+v", cfg)

	// TODO: Initialize and start gRPC server, data stores, etc.
	log.Printf("Application configured to run on gRPC port: %s", cfg.GRPCPort)

	log.Println("realtime-model-monitor started successfully.")
}
