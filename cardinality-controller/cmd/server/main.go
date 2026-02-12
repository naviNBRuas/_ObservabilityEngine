package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/navinBRuas/_ObservabilityEngine/cardinality-controller/pkg/cardinality"
)

func main() {
	configPath := flag.String("config", "config.yaml", "Path to configuration file")
	flag.Parse()

	// Load configuration
	config, err := cardinality.LoadConfig(*configPath)
	if err != nil {
		log.Printf("Warning: Failed to load config from %s: %v. Using defaults.", *configPath, err)
		config = cardinality.DefaultConfig()
	}

	// Create controller
	controller := cardinality.NewController(config)

	// Start server
	server := cardinality.NewServer(controller)
	
	port := config.Controller.Server.Port
	if port == 0 {
		port = 8080
	}
	
	if err := server.Start(port); err != nil {
		fmt.Fprintf(os.Stderr, "Server failed: %v\n", err)
		os.Exit(1)
	}
}

