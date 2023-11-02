package config

import (
	"log"
	"os"
	"strconv"
)

// Config holds all application-wide configuration parameters.
type Config struct {
	ServerPort          int
	DataStoreType       string // e.g., "postgres", "mongodb", "sqlite"
	DataStoreConnString string
	// Add more configuration parameters as features are implemented,
	// e.g., for XAI service endpoints, alerting thresholds, etc.
}

// LoadConfig loads configuration from environment variables,
// providing default values if not specified.
func LoadConfig() *Config {
	cfg := &Config{
		ServerPort:          50051, // Default gRPC server port
		DataStoreType:       "sqlite",
		DataStoreConnString: "file:monitor.db?cache=shared&mode=rwc", // Default SQLite connection string
	}

	if portStr := os.Getenv("MONITOR_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			cfg.ServerPort = port
		} else {
			log.Printf("Warning: Invalid MONITOR_PORT '%s', using default %d. Error: %v", portStr, cfg.ServerPort, err)
		}
	}

	if dsType := os.Getenv("DATASTORE_TYPE"); dsType != "" {
		cfg.DataStoreType = dsType
	}

	if dsConnStr := os.Getenv("DATASTORE_CONN_STRING"); dsConnStr != "" {
		cfg.DataStoreConnString = dsConnStr
	}

	log.Printf("Loaded configuration:\n"+
		"  Server Port: %d\n"+
		"  Data Store Type: %s\n"+
		"  Data Store Connection String: %s\n",
		cfg.ServerPort, cfg.DataStoreType, cfg.DataStoreConnString)

	return cfg
}
