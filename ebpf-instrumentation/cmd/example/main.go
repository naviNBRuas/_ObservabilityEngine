package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/navinBRuas/_ObservabilityEngine/ebpf-instrumentation"
)

func main() {
	config := ebpf.Config{
		Enabled:              true,
		TraceProcessCreation: true,
		BufferSize:           1024,
	}

	monitor, err := ebpf.NeweBPFMonitor(config)
	if err != nil {
		log.Printf("Failed to create monitor (this is expected if not running as root): %v", err)
		return
	}

	// Filter for this process
	// monitor.AddFilter(&ebpf.PIDFilter{PIDs: map[uint32]bool{uint32(os.Getpid()): true}})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down...")
		monitor.Shutdown(ctx)
		cancel()
	}()

	log.Println("Monitoring started. Press Ctrl+C to exit.")

	// Consume events
	go func() {
		for event := range monitor.Events() {
			fmt.Printf("Event: %+v\n", event)
		}
	}()
	
	<-ctx.Done()
}
