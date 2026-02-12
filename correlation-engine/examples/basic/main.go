package main

import (
	"fmt"
	"time"

	"github.com/navinBRuas/_ObservabilityEngine/correlation-engine/correlation"
)

func main() {
	fmt.Println("Starting Correlation Engine Example...")

	// Initialize engine
	config := correlation.Config{
		EnableAutoCorrelation: true,
		TimeWindowSize:        5 * time.Minute,
	}
	engine := correlation.NewCorrelationEngine(config)

	// Create signals
	sig1 := &correlation.Signal{
		ID:        "sig_cpu",
		Name:      "cpu_high",
		Source:    "web-server-01",
		Timestamp: time.Now(),
		Value:     95.0,
		Tags:      map[string]string{"env": "prod", "service": "web"},
	}

	sig2 := &correlation.Signal{
		ID:        "sig_latency",
		Name:      "high_latency",
		Source:    "web-server-01",
		Timestamp: time.Now().Add(100 * time.Millisecond),
		Value:     500.0,
		Tags:      map[string]string{"env": "prod", "service": "web"},
	}

	// Add signals
	if err := engine.AddSignal(sig1); err != nil {
		panic(err)
	}
	if err := engine.AddSignal(sig2); err != nil {
		panic(err)
	}

	fmt.Println("Signals added.")

	// Analyze Root Cause
	// We pass the signals we want to analyze
	signals := []*correlation.Signal{sig1, sig2}
	
	analysis := engine.AnalyzeRootCause(
		"inc_example_01",
		"performance_issue",
		signals,
	)

	fmt.Printf("\nAnalysis Results:\n")
	fmt.Printf("Incident ID: %s\n", analysis.IncidentID)
	fmt.Printf("Overall Confidence: %.2f\n", analysis.OverallConfidence)
	fmt.Printf("Found %d Potential Root Causes:\n", len(analysis.RootCauses))
	
	for i, rc := range analysis.RootCauses {
		fmt.Printf("  %d. %s (Prob: %.2f)\n", i+1, rc.Name, rc.Probability)
		fmt.Printf("     Desc: %s\n", rc.Description)
	}
}
