package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	syscall "syscall"
	"time"

	pipeline "github.com/navinBRuas/_ObservabilityEngine/metrics-pipeline"
)

func main() {
	// 1. Configure the pipeline
	config := &pipeline.Config{
		BufferSize:              10000,
		FlushInterval:           1 * time.Second,
		MaxBatchSize:            500,
		NumWorkers:              4,
		EnableDownsample:        true,
		DownsamplingRatio:       0.5, // Keep 50% of metrics
		DownsamplingMethod:      "hash",
		EnableCardinality:       true,
		MaxCardinality:          1000, // Strict limit for demo
		EnableCircuitBreaker:    true,
		CircuitBreakerThreshold: 10,
		CircuitBreakerTimeout:   5 * time.Second,
		RetryAttempts:           3,
		RetryBackoffMultiplier:  1.5,
		CompressionAlgorithm:    "gzip",
	}

	fmt.Println("Initializing Metrics Pipeline...")
	fmt.Printf("Configuration: Buffer=%d, Workers=%d, Downsample=%.2f\n", 
		config.BufferSize, config.NumWorkers, config.DownsamplingRatio)

	// 2. Create Pipeline
	p := pipeline.NewPipeline(config)
	
	// 3. Add Backends
	// In a real app, this would be a real Prometheus remote write endpoint
	promBackend := pipeline.NewPrometheusBackend("http://localhost:9090")
	p.AddBackend(promBackend)

	// 4. Start Simulation
	fmt.Println("Starting metric ingestion simulation...")
	
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		// Simulate high cardinality & high volume
		services := []string{"auth", "api", "db", "cache", "worker"}
		endpoints := []string{"/login", "/users", "/data", "/health", "/metrics"}
		statuses := []string{"200", "201", "400", "404", "500"}

		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				// Generate random metric
			svc := services[rand.Intn(len(services))]
			endpoint := endpoints[rand.Intn(len(endpoints))]
			status := statuses[rand.Intn(len(statuses))]

				// mix of low and high cardinality
			userID := fmt.Sprintf("user-%d", rand.Intn(2000)) // 2000 users > 1000 limit

			err := p.Ingest(&pipeline.Metric{
				Name: "http_request_duration_seconds",
				Type: pipeline.Histogram,
				Value: rand.Float64() * 2.0,
				Labels: map[string]string{
					"service": svc,
					"endpoint": endpoint,
					"status": status,
					"user_id": userID, // This triggers cardinality limiter
				},
				Timestamp: time.Now(),
			})

				if err != nil {
					// Expected for cardinality or buffer full
					// fmt.Printf("Drop: %v\n", err)
				}
			}
		}
	}()

	// 5. Run for a set time or until interrupt
	fmt.Println("Running for 10 seconds (Press Ctrl+C to stop early)...")
	select {
	case <-stop:
		fmt.Println("\nStopping...")
	case <-time.After(10 * time.Second):
		fmt.Println("\nSimulation finished.")
	}

	// 6. Graceful Shutdown
	if err := p.Close(); err != nil {
		fmt.Printf("Error closing pipeline: %v\n", err)
	} else {
		fmt.Println("Pipeline closed successfully.")
	}
}