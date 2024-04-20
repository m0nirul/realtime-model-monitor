package config

import (
	"log"
	"os"
	"strconv"
)

// Config holds the application's configuration parameters.
// In a real-world scenario, this might be loaded from a file (YAML, JSON) or more sophisticated env parsing.
type Config struct {
	GRPCPort  int
	HTTPPort  int
	StorePath string // Path for persistent data storage (e.g., SQLite file, base directory for other stores)
}

const (
	defaultGRPCPort  = 50051
	defaultHTTPPort  = 8080
	defaultStorePath = "./data"
)

// LoadConfig loads configuration from environment variables, applying defaults if not set.
func LoadConfig() *Config {
	cfg := &Config{}

	// Load GRPC Port
	grpcPortStr, ok := os.LookupEnv("GRPC_PORT")
	if ok {
		port, err := strconv.Atoi(grpcPortStr)
		if err != nil {
			log.Printf("WARNING: Invalid GRPC_PORT environment variable '%s'. Using default %d. Error: %v", grpcPortStr, defaultGRPCPort, err)
			cfg.GRPCPort = defaultGRPCPort
		} else {
			cfg.GRPCPort = port
		}
	} else {
		cfg.GRPCPort = defaultGRPCPort
	}

	// Load HTTP Port
	httpPortStr, ok := os.LookupEnv("HTTP_PORT")
	if ok {
		port, err := strconv.Atoi(httpPortStr)
		if err != nil {
			log.Printf("WARNING: Invalid HTTP_PORT environment variable '%s'. Using default %d. Error: %v", httpPortStr, defaultHTTPPort, err)
			cfg.HTTPPort = defaultHTTPPort
		} else {
			cfg.HTTPPort = port
		}
	} else {
		cfg.HTTPPort = defaultHTTPPort
	}

	// Load Store Path
	storePathStr, ok := os.LookupEnv("STORE_PATH")
	if ok {
		cfg.StorePath = storePathStr
	} else {
		cfg.StorePath = defaultStorePath
	}

	log.Printf("Configuration loaded: GRPC_PORT=%d, HTTP_PORT=%d, STORE_PATH=%s", cfg.GRPCPort, cfg.HTTPPort, cfg.StorePath)

	return cfg
}
