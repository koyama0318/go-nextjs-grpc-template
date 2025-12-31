package main

import (
	"os"
)

type Config struct {
	GRPCPort string
}

func Load() *Config {
	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "50051"
	}

	return &Config{
		GRPCPort: grpcPort,
	}
}
