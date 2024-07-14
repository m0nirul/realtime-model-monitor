package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds the application-wide configuration.
type Config struct {
	// GRPCPort is the port on which the gRPC server will listen.
	GRPCPort string
}

// LoadConfig loads the application configuration from environment variables
// and .env file. It returns a Config struct and an error if loading fails.
func LoadConfig() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	c := &Config{}

	// Load GRPCPort from environment variable, default to "50051"
	c.GRPCPort = os.Getenv("GRPC_PORT")
	if c.GRPCPort == "" {
		c.GRPCPort = "50051"
	}

	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return c, nil
}

// Validate checks if the loaded configuration is valid.
func (c *Config) Validate() error {
	if c.GRPCPort == "" {
		return fmt.Errorf("GRPC_PORT cannot be empty")
	}
	// Add more validation rules here as configuration fields grow
	return nil
}
