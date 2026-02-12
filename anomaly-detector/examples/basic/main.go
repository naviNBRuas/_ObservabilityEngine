package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/navinBRuas/_ObservabilityEngine/anomaly-detector"
)

func main() {
	fmt.Println("Starting Anomaly Detector Example...")

	// 1. Configure the detector
	config := &anomalydetector.Config{
		Sensitivity:        anomalydetector.SensitivityMedium,
		WindowSize:          50,
		AdaptiveThresholds:  true,
		UpdateInterval:      time.Minute,
	}

	detector := anomalydetector.NewAnomalyDetector(config)
	metricName := "server_cpu_usage"

	fmt.Printf("Training detector for metric: %s\n", metricName)

	// 2. Generate and train on normal data (Sine wave + noise)
	// Simulating 24 hours of data
	var trainingData []anomalydetector.DataPoint
	startTime := time.Now().Add(-24 * time.Hour)
	
	for i := 0; i < 1440; i++ { // Every minute for 24 hours
		t := startTime.Add(time.Duration(i) * time.Minute)
		
		// Normal pattern: Sine wave (period 60 min) + random noise
		// Value range approx 30-70
		val := 50.0 + 20.0*math.Sin(float64(i)*2*3.14159/60.0) + (rand.Float64()*5.0 - 2.5)
		
		trainingData = append(trainingData, anomalydetector.DataPoint{
			Timestamp: t,
			Value:     val,
		})
	}

	if err := detector.Train(metricName, trainingData); err != nil {
		fmt.Printf("Error training detector: %v\n", err)
		return
	}

	baseline := detector.GetBaseline(metricName)
	fmt.Printf("Baseline established. Mean: %.2f, StdDev: %.2f\n", baseline.Mean, baseline.StdDev)

	// 3. Simulate real-time monitoring with anomalies
	fmt.Println("\nSimulating real-time monitoring...")
	
	// Case A: Normal value
	normalPoint := &anomalydetector.DataPoint{
		Timestamp: time.Now(),
		Value:     52.0, // Within normal range
	}
	alert := detector.RecordMetric(metricName, normalPoint)
	if alert == nil {
		fmt.Println("[PASS] Normal value (52.0) detected as normal.")
	} else {
		fmt.Printf("[FAIL] Normal value (52.0) detected as ANOMALY! Confidence: %.2f\n", alert.Confidence)
	}

	// Case B: Spike Anomaly
	spikePoint := &anomalydetector.DataPoint{
		Timestamp: time.Now().Add(1 * time.Minute),
		Value:     120.0, // Huge spike
	}
	alert = detector.RecordMetric(metricName, spikePoint)
	if alert != nil {
		fmt.Printf("[PASS] Spike (120.0) detected! Severity: %s, Deviation: %.2f sigma\n", alert.Severity, alert.Deviation)
	} else {
		fmt.Println("[FAIL] Spike (120.0) NOT detected.")
	}

	// Case C: Drop Anomaly
	dropPoint := &anomalydetector.DataPoint{
		Timestamp: time.Now().Add(2 * time.Minute),
		Value:     0.0, // Sudden drop
	}
	alert = detector.RecordMetric(metricName, dropPoint)
	if alert != nil {
		fmt.Printf("[PASS] Drop (0.0) detected! Severity: %s, Deviation: %.2f sigma\n", alert.Severity, alert.Deviation)
	} else {
		fmt.Println("[FAIL] Drop (0.0) NOT detected.")
	}
    
    // Print stats
    stats := detector.GetMetricStats(metricName)
    fmt.Printf("\nFinal Stats: Count=%d, Last Mean=%.2f\n", int(stats["count"]), stats["mean"])
}